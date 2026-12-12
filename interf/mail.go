package interf

import (
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"main/tools"
	"net"
	"net/smtp"
	"strings"
	"time"
)

// Config lecture seule
var tlsConfig *tls.Config
var svrConfig *tools.SmtpCfg

// Fait une seule fois à l'init de l'application
func SetupSmtp(cfg *tools.SmtpCfg) {

	svrConfig = cfg

	// TLS config
	tlsConfig = tools.LoadTrustedCertFiles()

}

func EncodeSubject(subject string) string {
	b64 := base64.StdEncoding.EncodeToString([]byte(subject))
	return fmt.Sprintf("=?UTF-8?B?%s?=", b64)
}

func MySendMail(from string, dest string, data []byte) error {

	// Connect using TLS
	rawConn, err := net.DialTimeout("tcp", svrConfig.Host+":"+svrConfig.Port, 10*time.Second)
	if err != nil {
		return err
	}

	// borne en durée TOUTES les lectures/écritures suivantes
	//if err := rawConn.SetDeadline(time.Now().Add(60 * time.Second)); err != nil {
	//	rawConn.Close()
	//	return err
	//}

	conn := rawConn
	if strings.HasSuffix(svrConfig.Port, "465") {
		// SMTPS Implicite : port 465  ou 2465 ou 8465  ...
		tlsConn := tls.Client(rawConn, tlsConfig)
		if err = tlsConn.Handshake(); err != nil {
			rawConn.Close()
			return err
		}
		conn = tlsConn
	}
	// Check connection
	c, err := smtp.NewClient(conn, svrConfig.Host)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()

	// Vérifier que le serveur supporte STARTTLS
	if !strings.HasSuffix(svrConfig.Port, "465") {
		//if ok, _ := c.Extension("STARTTLS"); !ok {
		err = c.StartTLS(tlsConfig)
		if err != nil {
			return err
		}
		//}
	}
	// Quels mécanismes : PLAIN  ( LOGIN, CRAM, XOAUTH2 : non géré ! )
	if ok, mechs := c.Extension("AUTH"); ok {
		if !strings.Contains(mechs, "PLAIN") {
			tools.Fatal("pas d'authentification PLAIN")
		}
	} else {
		tools.Fatal("pas d'extension AUTH")
	}

	// Auth SMTP : classic  Plain on StartTLS
	auth := smtp.PlainAuth("", svrConfig.Ident, svrConfig.Password, svrConfig.Host)
	if err = c.Auth(auth); err != nil {
		return err
	}

	// Send email
	if err = c.Mail(from); err != nil {
		return err
	}
	if err = c.Rcpt(dest); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	if err != nil {
		return err
	}

	// Done
	err = w.Close()
	if err != nil {
		return err
	}

	err = c.Quit()
	if err != nil {
		return err
	}
	return nil
}
