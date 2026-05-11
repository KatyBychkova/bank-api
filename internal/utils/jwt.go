package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtKey = []byte("super_secret_key")

func GenerateJWT(userID string) (string, error) {
    claims := jwt.RegisteredClaims{
        Subject: userID,
        ExpiresAt: jwt.NewNumericDate(
            time.Now().Add(24*time.Hour),
        ),
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

    return token.SignedString(jwtKey)
}