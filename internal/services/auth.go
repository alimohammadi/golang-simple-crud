package services

import (
	"errors"

	"github.com/golang-jwt/jwt/v4"
)

type AuthService struct {
    Secret []byte
}

type Claims struct {
    UserID int `json:"user_id"`
    jwt.RegisteredClaims
}

func (s AuthService) ValidateJWT(tokenString string) (int, error) {
    claims := &Claims{}

    token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
        return s.Secret, nil
    })

    if err != nil || !token.Valid {
        return 0, errors.New("invalid token")
    }

    return claims.UserID, nil
}
