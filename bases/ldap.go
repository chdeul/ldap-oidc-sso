package bases

import (
	"fmt"
	obj "main/objets"
	"main/tools"
	"strings"

	"github.com/go-ldap/ldap/v3"
)

func LdapOpen(pass string) (any, error) {

	// Connection open
	l, err := ldap.DialURL(tools.Cfg.Ldap.Url)
	if l == nil || err != nil {
		tools.Panic("LDAP Open: %v", err)
		return l, err
	}
	if pass != "" {
		// Bind with the admin dn
		err = l.Bind(tools.Cfg.Ldap.Bind, pass)
	} else {
		//  Read only
		err = l.UnauthenticatedBind("")
	}
	if err != nil {
		tools.Panic("LDAP Bind: %v", err)
	}
	return l, err
}

func LdapClose(conn any) {

	// Cast the any parameter
	l, _ := conn.(*ldap.Conn)
	if l != nil {
		l.Close()
	}
}

// ------------------ Users ------------------

func LdapGetUser(conn any, identifiant string) *obj.User {

	// Check pattern : identifiant + * , sans ( ) \
	if strings.ContainsAny(identifiant, "()\\") {
		tools.Warn("LdapGetUser: Malformed search pattern")
		return nil
	}
	rech := fmt.Sprintf(tools.Cfg.Ldap.Users.Search, identifiant)
	user := ldapSearchExpr(conn, rech)
	if user != nil {
		user.MotDePasse = ""
	}
	return user
}

func LdapGetUserFromEmail(conn any, email string) *obj.User {

	// Check pattern : email sans ( ) \
	if strings.ContainsAny(email, "()\\") {
		tools.Warn("LdapGetUserFromEmail: Malformed mail address")
		return nil
	}
	// Recherche sur mail
	rech := fmt.Sprintf(tools.Cfg.Ldap.Users.SearchMail, email)
	user := ldapSearchExpr(conn, rech)
	if user != nil {
		user.MotDePasse = ""
	}
	return user
}

func ldapSearchExpr(conn any, rech string) *obj.User {
	l, _ := conn.(*ldap.Conn)

	cfg := tools.Cfg.Ldap
	usersDnRoot := cfg.Users.Path + "," + cfg.Root

	att := strings.Split(cfg.Users.Fields, "|")
	if !tools.Assert(len(att) == 5, "Ref Ldap fields") {
		return nil
	}
	// Filter on objets of users, and this identifiant pattern
	searchRequest := ldap.NewSearchRequest(usersDnRoot, scope(cfg.Users.Scope),
		ldap.NeverDerefAliases, 0, 0, false, rech, att, nil)

	// Search for the matching usernames
	sr, err := l.Search(searchRequest)
	if err != nil {
		tools.Error("ldapSearchExpr: error %v", err)
		return nil
	}
	// Must be uniq
	nb := len(sr.Entries)
	if nb != 1 {
		if nb > 1 {
			tools.Warn("Ldap Get User: Too many User entries returned")
		}
		return nil
	}
	// Get it
	entry := sr.Entries[0]
	tools.Check(len(entry.Attributes) == 5, "Ldap search att")

	// Get essentials attributes
	user := obj.User{
		Uid:         entry.GetAttributeValue(att[0]),
		Identifiant: entry.GetAttributeValue(att[1]),
		NomComplet:  entry.GetAttributeValue(att[2]),
		AdresseMail: entry.GetAttributeValue(att[3]),
		Roles:       entry.GetAttributeValue(att[4])}

	// userPassword not get,  replaced by dn !
	user.MotDePasse = entry.DN
	return &user
}

func LdapSetPassword(conn any, identifiant string, pass string) error {

	// Check pattern : identifiant, sans ( ) \
	if strings.ContainsAny(identifiant, "()\\") {
		return tools.Error("LdapSetPassword: Malformed username")
	}
	// Cherche le dn  de l'utilisateur
	rech := fmt.Sprintf(tools.Cfg.Ldap.Users.Search, identifiant)
	user := ldapSearchExpr(conn, rech)
	if user == nil {
		return tools.Error("LdapSetPassword: user not found")
	}
	dn := user.MotDePasse

	// Modification du mot de passe avec encryptage
	passwordRequest := ldap.NewPasswordModifyRequest(dn, "", pass)

	// Set Password
	l, _ := conn.(*ldap.Conn)
	_, err := l.PasswordModify(passwordRequest)
	if err != nil {
		return tools.Error("LdapSetPassword: error %v", err)
	}
	return nil
}

func LdapCheckPassword(identifiant, passwd string) bool {

	// Check pattern : identifiant, sans ( ) \
	if strings.ContainsAny(identifiant, "()\\") {
		tools.Error("LdapCheckPassword: malformed username")
		return false
	}
	// Local Connection open  close
	l, err := ldap.DialURL(tools.Cfg.Ldap.Url)
	if l == nil || err != nil {
		tools.Error("LdapCheckPassword: error  %v", err)
		return false
	}
	defer l.Close()

	// Cherche le dn  de l'utilisateur
	rech := fmt.Sprintf(tools.Cfg.Ldap.Users.Search, identifiant)
	user := ldapSearchExpr(l, rech)
	if user == nil {
		tools.Debug("LdapCheckPassword: user not found")
		return false
	}
	userdn := user.MotDePasse

	// Bind as the user to verify their password
	err = l.Bind(userdn, passwd)
	return err == nil
}

// Deep of searching from config
func scope(name string) int {

	switch name {
	case "BaseObject":
		return ldap.ScopeBaseObject
	case "SingleLevel":
		return ldap.ScopeSingleLevel
	case "WholeSubtree":
		return ldap.ScopeWholeSubtree
	case "Children":
		return ldap.ScopeChildren
	default:
		return ldap.ScopeChildren
	}
}
