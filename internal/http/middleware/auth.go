package middleware

import (
	"context"
	"net/http"

	"github.com/golang-jwt/jwt"
	"github.com/wingo-bingo/streaming/internal/app"
	"github.com/wingo-bingo/streaming/internal/http/handlers"
)

var jwtKey = []byte("secret_key")

func AuthMiddleware(app *app.Application) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie("token")
			if err != nil {
				http.Error(w, "Unauthorized4", http.StatusUnauthorized)
				return
			}

			tokenStr := cookie.Value

			claims := &handlers.Claims{}
			token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
				return jwtKey, nil
			})

			if err != nil || !token.Valid {
				http.Error(w, "Unauthorized2", http.StatusUnauthorized)
				return
			}

			// Save username in context for protected handlers
			ctx := context.WithValue(r.Context(), "username", claims.Username)
			r = r.WithContext(ctx)

			next.ServeHTTP(w, r)
		})
	}
}
