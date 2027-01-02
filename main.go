package main

import (
	"context"
	_ "embed"
	"errors"
	"main/interf"
	"main/openidc"
	storage "main/openidc/Storage"
	"main/tools"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func main() {

	// ---- Initialisations générales ----
	tools.Info("Début Oidc SSO")

	// Initialisation  Config ( relative to env WORKSPACE_DIR )
	tools.LoadConfig("config.yml")

	// Config envoi Mail
	interf.SetupSmtp(&tools.Cfg.Smtp)

	// Users Directory for OIDC  : on Agréments openldap
	users := storage.NewUserStore("")
	defer storage.CloseStore(users)

	// Store for OIDC features (ldap + config file + memory)
	store := storage.NewStorage(users)

	// Oidc protocol : /oidc/authorize	/oidc/userinfo etc
	openidc.SetupServer(store)

	// Oidc UI  : sso login page
	openidc.SetupSsoUi()

	// health checks
	tools.InitChecks(store)

	// Serveur HTTP
	svr := &http.Server{
		TLSConfig: tools.LoadTrustedCertFiles(),
		Addr:      tools.Cfg.Server.ListenIp + ":" + tools.Cfg.Server.Port,
		Handler:   http.DefaultServeMux,
	}
	// Sur Ctrl C ou kill
	go detecterArret(svr)

	if tools.Cfg.Server.Protocol == "https" {
		// https : en production pour transfert mots de passe crypté
		err := svr.ListenAndServeTLS(tools.Cfg.Server.CertFile, tools.Cfg.Server.KeyFile)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			tools.Fatal("TLS Server fail to start :  %v", err)
		}
	} else {
		// Http pour test
		err := svr.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			tools.Fatal("Server fail to start :  %v", err)
		}
	}
	tools.Info("Fin Oidc SSO")
}

func detecterArret(svr *http.Server) {

	// Capture CTRL+C ou kill -SIGINT
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)

	tools.Info("Serveur web prêt : %s", tools.Cfg.Server.UsedUrl+
		tools.Cfg.Openidc.Server.ContextPath+"/auth/login")

	<-stop // On attend le signal

	tools.Info("Arrêt demandé...")

	// Timeout pour l'arrêt propre
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Arrêt propre
	if err := svr.Shutdown(ctx); err != nil {
		tools.Fatal("Arrêt forcé: %v", err)
	}
}
