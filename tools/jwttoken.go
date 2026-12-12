package tools

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt"
)

const (
	// Config Private key, default
	secretkey = "ma_Clef!Secrète."
)

// Agrement JWT token ( 12h max, visible info, signed, for web ui, cookie or header )
func CreateToken(ident, profil, oidcToken string) (string, error) {

	secret := Cfg.Server.TokenSecret
	if secret == "" {
		secret = secretkey
	}

	// Creation with expiration date, no refresh token
	maxAge := 60 * 60 * 10                                            // seconds => 10h => 1 jour ouvré
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{ // HMAC-SHA 256
		"identifiant": ident,                                                      // Username
		"profil":      profil,                                                     // Droits
		"ssotoken":    oidcToken,                                                  // empty  or  sso token
		"exp":         time.Now().Add(time.Duration(maxAge) * time.Second).Unix(), // Expiration
	})
	// Sign and get the complete encoded token as a string using the secret
	return token.SignedString([]byte(secret))
}

func ParseToken(tokenString string) (ident, profil, oidcToken string) {

	secret := Cfg.Server.TokenSecret
	if secret == "" {
		secret = secretkey
	}

	// Decode
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})
	// Si mauvais
	if err != nil {
		// Utilisateur vide
		return "", "", ""
	}

	// Extrait les données
	claims, ok := token.Claims.(jwt.MapClaims)

	// Si Invalid ou Expiré
	if !ok || !token.Valid {
		// Utilisateur vide
		return "", "", ""
	}

	// Return data ( identifiant et profil de droits )
	return claims["identifiant"].(string), claims["profil"].(string), claims["ssotoken"].(string)
}
