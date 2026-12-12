package bases

import (
	"main/tools"
	"os"
	"testing"
)

// Prerequis  une base openldap qui tourne
//  Avec un user : uid:"1" sn:"utest" cn:"Un Test" mail:"un.test@localhost.org" title:""
//  configurée dans  config_default.yml

func TestMain(m *testing.M) {
	tools.LoadAnyConfig("config_default.yml", &tools.Cfg)
	os.Exit(m.Run())
}

func TestLdap(t *testing.T) {
	var l any
	var e error

	// authentifié
	l, e = LdapOpen(tools.Cfg.Ldap.Password)
	{
		tools.Tcheck(t, l, "LdapOpen")
		tools.TEcheck(t, e, "LdapOpen")

		u := LdapGetUser(l, "utest")
		tools.Tcheck(t, u != nil && u.NomComplet == "Un Test" && u.AdresseMail == "un.test@localhost.org", "LdapGetUser")

		e = LdapSetPassword(l, "utest", "AbcdEf=$123")
		tools.TEcheck(t, e, "LdapSetPassword")
	}
	LdapClose(l)

	// Anonyme
	l, e = LdapOpen("")
	defer LdapClose(l)
	tools.Tcheck(t, l, "LdapOpen")
	tools.TEcheck(t, e, "LdapOpen")

	u := LdapGetUser(l, "utest")
	tools.Tcheck(t, u != nil && u.NomComplet == "Un Test" && u.AdresseMail == "un.test@localhost.org", "LdapGetUser")
	{
		// Anonyme reconnexion/deconnexion interne
		ok := LdapCheckPassword("utest", "AbcdEf=$123")
		tools.Tcheck(t, ok, "LdapCheckPassword")
	}
	tools.Tcheck(t, l, "LdapOpen")
	tools.TEcheck(t, e, "LdapOpen")

	u = LdapGetUser(l, "utest")
	tools.Tcheck(t, u == nil, "LdapGetUser")
}
