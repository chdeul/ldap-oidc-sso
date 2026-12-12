package tools

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"reflect"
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
			FormLogin   string
			LogoutPath  string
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

	loadEnvVars()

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

func loadEnvVars() {
	// Pour chaque option de config : surcharge si/par var env SSO_XXX_YYY_ZZZ = NewValue
	walkCfgEnv(reflect.ValueOf(Cfg), "SSO")
}

func walkCfgEnv(v reflect.Value, prefix string) {

	// Analyse une struct par reflexion
	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i)
		name := strings.ToUpper(field.Name) // UPPER case
		if prefix != "" {
			name = prefix + "_" + name // XXX_YYY
		}
		// Si le champ est une struct, on parcourt ses champs à leur tour.
		if value.Kind() == reflect.Struct {
			walkCfgEnv(value, name)
			continue
		} else if value.Kind() == reflect.Slice || value.Kind() == reflect.Array {
			for i := 0; i < value.Len(); i++ {
				walkCfgEnv(value.Index(i), fmt.Sprintf("%s_%d", name, i))
			}
			continue
		} else if v.CanInterface() {
			// Valeur simple reprise de la var d'env
			ve, ok := os.LookupEnv(name)
			if ok { // si existe
				value.SetString(ve)
				fmt.Printf("%s: %v\n", name, value.String())
			}
		}
	}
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
