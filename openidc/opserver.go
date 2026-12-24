package openidc

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"main/interf"
	storage "main/openidc/Storage"
	"main/tools"
	"net/http"
	"strconv"
	"strings"

	"github.com/zitadel/oidc/v3/pkg/op"
	"golang.org/x/text/language"
)

// static web server content embed in binary.
//
//go:embed oidc-ui/*
var resources embed.FS

var store *storage.Storage
var provider *op.Provider

// Gère les Form submit POST  de oidc/ui/auth/login et renew
func formManagement(w http.ResponseWriter, r *http.Request) {

	// Requete de fetch GET urls front Logout sur le SSO ** get urls logout **
	if r.Method == "GET" && strings.Contains(r.URL.Path, "/auth/logout") {

		// inject list of logout urls of all clients
		list := map[string]string{}
		for _, cl := range tools.Cfg.Openidc.Server.Registered {
			if cl.FrontLogout != "" {
				list[cl.Ident] = cl.FrontLogout
			}
		}
		// Return json pour remplir le front logout.html
		jsond, err := json.Marshal(list)
		if err != nil {
			fmt.Println("error json list ot logout client urls")
		}
		w.Write(jsond)
		return
	}
	// Requete de fetch GET username logué sur le SSO ** get logged **
	if r.Method == "GET" && strings.Contains(r.URL.Path, "/auth/logged") {

		// Session global management Get cookie : déjà logué dans sso ?
		cook, err := r.Cookie("JWTAgrementsSSO")
		if err == nil && cook.Value != "" {

			// Decode and check validity du jeton
			identifiant, _, info := tools.ParseToken(cook.Value)
			if info == "SSO-Global" {
				// User logué
				jsond, _ := json.Marshal(identifiant)
				w.Write(jsond)
				return
			}
		}
		// Return no username
		jsond, _ := json.Marshal("")
		w.Write(jsond)
		return
	}

	// Validation des Form login, renew ou logout
	if r.Method != "POST" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	// Form submitted ( login, logout et renew )
	r.ParseForm()

	// Requete de fin de Logout.html sur le SSO ** logout **
	if strings.Contains(r.URL.Path, "/auth/logout") {

		// Le client a choisi un logout global
		isglob := r.FormValue("Global")
		if isglob != "false" {

			// Delete globale session (cookie)
			issecure := strings.HasPrefix(tools.Cfg.Server.UsedUrl, "https")
			cook := http.Cookie{Name: "JWTAgrementsSSO", Value: "",
				Path: tools.Cfg.Openidc.Server.ContextPath, MaxAge: -1, // Delete
				HttpOnly: true, Secure: issecure, SameSite: http.SameSiteLaxMode}
			http.SetCookie(w, &cook)

			// Les front logout ont été faits par la page logout.html
		}
		// Option possibles : post_logout_redirect_uri
		postLogout := r.FormValue("Redirect")
		if postLogout != "" {
			http.Redirect(w, r, postLogout, http.StatusFound)
			return
		}
		// Revient sur la page index.html
		http.Redirect(w, r, tools.Cfg.Openidc.Server.SsoUiPath+"/index.html", http.StatusFound)
		return
	}

	// Data of form submitted ( login et renew )
	identifiant := r.FormValue("Identifiant") // Ou Email
	password := r.FormValue("MotDePasse")
	email := ""
	if strings.Contains(identifiant, "@") {
		email = identifiant // oui Email
		identifiant = ""
	}
	requestId := r.FormValue("RequestId")
	uri := tools.Cfg.Server.UsedUrl + tools.Cfg.Openidc.Server.SsoUiPath

	// Requete de ** Login ** sur le SSO
	if strings.Contains(r.URL.Path, "/auth/login") {

		// get identifiant from email
		if identifiant == "" {
			u := interf.AnnReadUserFromEmail(email)
			if u != nil {
				identifiant = u.Identifiant
			}
		}
		var err error
		if identifiant == "" || password == "" {
			err = fmt.Errorf("Login Form data incorrectes")
		} else if requestId != "" {
			// Login verification  des données  et check requestID
			err = store.CheckUsernamePassword(identifiant, password, requestId)
		} else {
			err = store.CheckUsernamePasswordSimple(identifiant, password)
		}
		if err == nil {
			// Cree/recree le token de session globale
			ssotoken, err := tools.CreateToken(identifiant, "", "SSO-Global")
			issecure := strings.HasPrefix(tools.Cfg.Server.UsedUrl, "https")
			if err == nil {
				// Cookie de path /oidc
				cook := http.Cookie{Name: "JWTAgrementsSSO", Value: ssotoken,
					Path:     tools.Cfg.Openidc.Server.ContextPath,
					HttpOnly: true, Secure: issecure, SameSite: http.SameSiteLaxMode}
				age := tools.Cfg.Openidc.Server.AgeCookie
				if age != "" && age != "session" {
					cook.MaxAge, err = strconv.Atoi(age)
				}
				// Renvoie au navigateur
				http.SetCookie(w, &cook)
			}
			// auth seule sans client
			if requestId == "" {
				path := tools.Cfg.Openidc.Server.SsoUiPath + "/index.html"
				http.Redirect(w, r, path, http.StatusFound)
				return
			}
			// Ok , retourne sur l'application client callback
			callback := op.AuthCallbackURL(provider)
			path := tools.Cfg.Openidc.Server.ContextPath + callback(context.Background(), requestId)
			http.Redirect(w, r, path, http.StatusFound)

		} else {
			// Retourne l'erreur que l'interface web html
			url := uri + tools.Cfg.Openidc.Server.PageLogin
			query := "?requestId=" + requestId + "&error=Identifiant ou Mot de passe incorrect"
			http.Redirect(w, r, url+query, http.StatusFound)
		}
		return
	}
	// Renouvellement mot de passe SSO  ** renew **
	if strings.Contains(r.URL.Path, "/auth/renew") {

		// Url de retour dans le mail, qui sera appelée avec la clef
		url := uri + tools.Cfg.Openidc.Server.PageLogin + "?requestId="

		// Renouvellement mot de passe 2 étapes : send mail, puis setpassword
		msg, _ := interf.RenewPassword(identifiant, password, email, requestId, url)
		url = uri + tools.Cfg.Openidc.Server.PageLogout + "?msg=" + msg
		http.Redirect(w, r, url, http.StatusFound)
		return
	}

	// Requete non prévue, iconnue
	tools.Warn("Requête inconnue", r.URL.Path)
	w.WriteHeader(http.StatusNoContent)
}

// init : GET Global session login  ou  login.htlm
func startAuthManagement(w http.ResponseWriter, r *http.Request) {

	// Initial call from Client
	if r.Method != "GET" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	// Affichera la page de saisie login mot de passe, a priori
	path := tools.Cfg.Openidc.Server.SsoUiPath + tools.Cfg.Openidc.Server.PageLogin

	// Requete de ** Login sur le SSO **  ( get authorize du client )
	if strings.Contains(r.URL.Path, "/auth/login") {

		// requestId Doit etre present (voir loginURLMaker) si appel depuis client
		requestId := r.URL.Query().Get("requestId")
		if requestId == "" {
			// Sinon page login sans reqid ( pas de client )
			http.Redirect(w, r, path, http.StatusFound)
			return
		}

		// Affichera la page de saisie login mot de passe, avec reqid
		path = path + "?requestId=" + requestId

		// Session global management Get cookie : déjà logué dans sso ?
		cook, err := r.Cookie("JWTAgrementsSSO")
		if err == nil && cook.Value != "" {

			// Decode and check validity du jeton
			identifiant, _, info := tools.ParseToken(cook.Value)
			if info == "SSO-Global" && identifiant != "" {

				// Valide authrequest du sso ( sans resaisi mot de passe)
				err = store.CheckUsername(identifiant, requestId)
				if err != nil {
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				// Ok , retourne directement sur l'application client callback (sans page relogin)
				callback := op.AuthCallbackURL(provider)
				path = tools.Cfg.Openidc.Server.ContextPath + callback(context.Background(), requestId)
			}
		}
	}
	// Requete alternative à page de logout.html (global logout silencieux)
	if strings.Contains(r.URL.Path, "/auth/logout") {

		// Delete globale session (cookie)
		issecure := strings.HasPrefix(tools.Cfg.Server.UsedUrl, "https")
		cook := http.Cookie{Name: "JWTAgrementsSSO", Value: "",
			Path: tools.Cfg.Openidc.Server.ContextPath, MaxAge: -1, // Delete
			HttpOnly: true, Secure: issecure, SameSite: http.SameSiteLaxMode}
		http.SetCookie(w, &cook)

		// Backlogout : TODO ?

		// Query possibles : client_id, post_logout_redirect_uri
		clientId := r.URL.Query().Get("client_id")
		postLogout := r.URL.Query().Get("post_logout_redirect_uri")
		if postLogout != "" {
			path = postLogout
			if clientId != "" {
				path = path + "?client_id=" + clientId
			}
		} else {
			// Affiche la page de index.html , sinon par défaut
			path = tools.Cfg.Openidc.Server.SsoUiPath + "/index.html"
		}
	}
	// Redirect vers ce path
	http.Redirect(w, r, path, http.StatusFound)
}

// We use the login UI and pass the (auth request) id
func loginURLMaker(requestId string) string {
	return tools.Cfg.Server.UsedUrl + tools.Cfg.Openidc.Server.ContextPath + "/auth/login?requestId=" + requestId
}

// We use the logout page ( DefaultLogoutRedirectURI if postLogout is not configured )
func logoutURLMaker() string {
	return tools.Cfg.Server.UsedUrl + tools.Cfg.Openidc.Server.SsoUiPath + tools.Cfg.Openidc.Server.PageLogout
}

// Enregistre les clients Oidc, dont moi même
func registerClients() {

	// Clients from config files
	for _, cl := range tools.Cfg.Openidc.Server.Registered {
		if cl.Secret != "" && cl.Callback != "" {
			client := storage.WebClient(cl.Ident, cl.Secret, loginURLMaker, cl.Callback, cl.PostLogout, cl.FrontLogout)
			storage.RegisterClients(client)
		}
	}
}

// Register a new client in storage/clients.go to use it
func SetupServer(storage *storage.Storage) (*op.Provider, error) {

	// Glbal variable
	store = storage

	// Clients from config file
	registerClients()

	// the OpenID Provider requires a 32-byte key for (token) encryption
	key := sha256.Sum256([]byte("$agréments!"))

	config := &op.Config{

		CryptoKey: key,

		// will be used if the end_session endpoint is called without a post_logout_redirect_uri
		DefaultLogoutRedirectURI: logoutURLMaker(),

		//enables code_challenge_method S256 for PKCE (and therefore PKCE in general)
		CodeMethodS256: true,

		// enables additional client_id/client_secret authentication by form post (not only HTTP Basic Auth)
		AuthMethodPost: true,

		// enables additional authentication by using private_key_jwt
		AuthMethodPrivateKeyJWT: true,

		// enables refresh_token grant use
		GrantTypeRefreshToken: true,

		// enables use of the `request` Object parameter
		RequestObjectSupported: true,

		// we'll set the here accordingly
		SupportedUILocales: []language.Tag{language.French},

		SupportedClaims: []string{"openid", "profile", "email", "role"},
		SupportedScopes: []string{"sub", "email", "preferred_username", "name", "roles"},
	}
	// Cree le serveur OIDC
	var err error
	path := tools.Cfg.Openidc.Server.ContextPath
	providerPath := tools.Cfg.Server.UsedUrl + path + "/"
	provider, err = op.NewProvider(config, store, op.StaticIssuer(providerPath), op.WithAllowInsecure())
	if err != nil {
		panic(err)
	}
	// Http Serve les requetes oidc standars
	//	/healthz	/ready	/.well-known/openid-configuration	/oauth/token	/oauth/introspect
	//	/callback	/authorize	/userinfo	/revoke		/end_session	/keys	/device_authorization
	http.Handle(path+"/", http.StripPrefix(path, provider))
	return provider, err
}

func SetupSsoUi() error {

	// Http serve static resources oidc/ui/* ( html, js, css, img, fonts )
	var fsr http.Handler
	if tools.Cfg.Openidc.Server.EmbedUI {
		sfs, e := fs.Sub(resources, "oidc-ui")
		if e != nil {
			tools.Fatal("FS Server fail :  %v", e)
		}
		fsr = http.FileServer(http.FS(sfs))
	} else {
		fsr = http.FileServer(http.Dir("openidc/oidc-ui"))
	}
	path := tools.Cfg.Openidc.Server.SsoUiPath
	http.Handle(path+"/", http.StripPrefix(path+"/", fsr))

	// Http Serve le login logout  /oidc/auth/login  /oidc/auth/ui/login
	http.HandleFunc(tools.Cfg.Openidc.Server.ContextPath+"/auth/", startAuthManagement)
	http.HandleFunc(tools.Cfg.Openidc.Server.SsoUiPath+"/auth/", formManagement)
	return nil
}
