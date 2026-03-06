package jwtutil

import (
	"errors"
	"os"

	"github.com/golang-jwt/jwt"
)

func ParseToken(idToken string) (int, string, error) {

	token, err := jwt.ParseWithClaims(idToken, &TokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}

		signingKey := os.Getenv("SIGNING_KEY")

		return []byte(signingKey), nil
	})
	if err != nil {
		return 0, "", err
	}

	claims, ok := token.Claims.(*TokenClaims)

	if !ok {
		return 0, "", errors.New("token claims are not of type *tokenClaims")
	}

	return claims.UserID, claims.Username, nil
}
