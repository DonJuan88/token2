package utils

import (
	"time"

	"github.com/DonJuan88/token2/config"
	"github.com/golang-jwt/jwt/v5"
)

var SecretKey = []byte(config.ENV.TOKEN_LOGIN)

func GenerateJWT(username string, role string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": username,
		"role":     role,
		"exp":      time.Now().Add(time.Hour * 2).Unix(),
	})
	return token.SignedString(SecretKey)
}
