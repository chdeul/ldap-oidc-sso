package tools

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"reflect"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v4"
)

type SmtpCfg struct {
	Ident    string
	Password string
	Host     string
	Port     string
}

// Structure de données de config
type Config struct {
	Logging string
	LogTime bool
	Server  struct {
		Protocol    string
		ListenIp    string
		Port        string
		CertFile    string
		KeyFile     string
		UsedUrl     string
		TokenSecret string
		RootCA      string
		Insecure    bool
	}
	Smtp    SmtpCfg
	Openidc struct {
		Server struct {
			ContextPath string
			SsoUiPath   string
			PageLogin   string
			PageLogout  string
			AgeCookie   string
			EmbedUI     bool
			Registered  []struct {
				Ident       string
				Secret      string
				Callback    string
				PostLogout  string
				FrontLogout string
			}
		}
	}
	Ldap struct {
		Url      string
		Root     string
		Bind     string
		Password string
		Users    struct {
			Search     string
			SearchMail string
			Fields     string
			Path       string
			Scope      string
		}
	}
}

// Config globale chargée
var Cfg Config

// Workspace Dir : root dir of relative config filepath
var Wsd string // env WORKSPACE_DIR

// init Workspace Dir
func init() {
	Wsd = os.Getenv("WORKSPACE_DIR")
	if Wsd == "" {
		Warn("env WORKSPACE_DIR undefined, default: ./")
		Wsd = "."
	}
}

// calcule un Chemin relatif au workspace dir
func CfgFilename(filepath string) string {
	if !strings.HasPrefix(filepath, "/") {
		filepath = Wsd + "/" + filepath
	}
	return filepath
}

// Recuperer du json
func Decode(r *http.Request, obj interface{}) {
	json.NewDecoder(r.Body).Decode(&obj)
}

// Envoyer du json
func Encode(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func LoadConfig(filepath string) {

	// Lecture fichier
	err := LoadAnyConfig(filepath, &Cfg)
	AssertError(err, "Load config fail %v", err)

	// Override by any env var
	loadEnvVars(&Cfg)

	// Normalisation des context path configuré  "/" => ""   "/toto" => "/toto"
	if Cfg.Openidc.Server.ContextPath == "/" {
		Cfg.Openidc.Server.ContextPath = ""
	}
	if Cfg.Openidc.Server.SsoUiPath == "/" {
		Cfg.Openidc.Server.SsoUiPath = ""
	}
	// Pas de date et heure sur les log et coloré (dev)
	if !Cfg.LogTime {
		LogWithColor(true)
		log.SetFlags(0)
	}
	// Positionne le niveau de log
	SetLogLevel(Cfg.Logging)
}

// Surchare la config avec des var d'env éventuelles
func loadEnvVars(cfg *Config) {
	walkObjEnv(reflect.ValueOf(cfg).Elem(), "RP")
}

// Traite un objet structure
func walkObjEnv(v reflect.Value, prefix string) {

	// comence par une structure
	if v.Kind() != reflect.Struct {
		fmt.Println("Wrong cfg object")
		return
	}
	t := v.Type()

	// Pour chaque champ
	for i := range v.NumField() {

		field := t.Field(i)
		value := v.Field(i)

		// Ignorer les champs non exportés
		if !value.CanSet() {
			fmt.Println("Wrong cfg on ", field.Name)
			continue
		}
		// nom de champ Prefixé
		name := strings.ToUpper(field.Name)
		if prefix != "" {
			name = prefix + "_" + name
		}
		// Chacun
		walkEltEnv(value, name)
	}
}

// Traite une valeur
func walkEltEnv(value reflect.Value, name string) {

	switch value.Kind() {

	// sous structure
	case reflect.Struct:
		walkObjEnv(value, name)

	// liste, ou map
	case reflect.Slice, reflect.Array:
		for i := 0; i < value.Len(); i++ {
			walkEltEnv(value.Index(i), fmt.Sprintf("%s_%d", name, i))
		}
	// Valeur simple
	default:
		// fmt.Println(name)
		// Cherche si cette var d'env existe
		if ve, ok := os.LookupEnv(name); ok {
			// Range sa valeur dans la config
			if err := setScalar(value, ve); err != nil {
				fmt.Printf("Env cfg error on  %s: %v\n", name, err)
			}
		}
	}
}

// Convertit une string d'env vers le type Go du champ.
func setScalar(v reflect.Value, s string) error {

	switch v.Kind() {

	case reflect.String:
		v.SetString(s)

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(s, 10, v.Type().Bits())
		if err != nil {
			return err
		}
		v.SetInt(n)

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := strconv.ParseUint(s, 10, v.Type().Bits())
		if err != nil {
			return err
		}
		v.SetUint(n)

	case reflect.Float32, reflect.Float64:
		f, err := strconv.ParseFloat(s, v.Type().Bits())
		if err != nil {
			return err
		}
		v.SetFloat(f)

	case reflect.Bool:
		b, err := strconv.ParseBool(s)
		if err != nil {
			return err
		}
		v.SetBool(b)

	default:
		return fmt.Errorf("Type non supporté: %s", v.Kind())
	}
	return nil
}

// Charge une configuration yaml
func LoadAnyConfig(filepath string, ptr any) error {

	// Configuration file path : Relative to workspace dir ( env WORKSPACE_DIR )
	data, err := os.ReadFile(CfgFilename(filepath))
	if err != nil {
		Error("Fichier config %s non trouvé", filepath)
		return err
	}
	if err := yaml.Unmarshal(data, ptr); err != nil {
		Error("Fichier config erroné : %s", err)
		return err
	}
	return err
}
