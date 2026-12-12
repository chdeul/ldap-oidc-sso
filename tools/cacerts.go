package tools

import (
	"crypto/tls"
	"crypto/x509"
	"os"
)

// Trust cert for Resty client
func LoadTrustedCertFiles() *tls.Config {

	// Pas de root CA certificates
	if Cfg.Server.RootCA == "" {
		return nil
	}
	caCert, err := os.ReadFile(CfgFilename(Cfg.Server.RootCA))
	CheckError(err, "Fichier certificat https non chargé : %v", err)

	caCertPool := x509.NewCertPool()
	caCertPool.AppendCertsFromPEM(caCert)
	return &tls.Config{
		MinVersion:         tls.VersionTLS12,
		RootCAs:            caCertPool,
		InsecureSkipVerify: Cfg.Server.Insecure,
		// ServerName:      Cfg.xxxx.Host,
	}
}
