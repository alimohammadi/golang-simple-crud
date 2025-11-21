package handlers

import (
	"context"
	"net/http"

	"github.com/golang-jwt/jwt"
)

type contextKey string

const userContextKey = contextKey("user")

func (a *AuthHandler) JWTAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get token from cookie
		cookie, err := r.Cookie("token")
		if err != nil {
			a.App.ErrorResponse(w, http.StatusUnauthorized, "missing or invalid token")
			return
		}

		tokenString := cookie.Value
		claims := &Claims{}

		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return jwtKey, nil
		})

		if err != nil || !token.Valid {
			a.App.ErrorResponse(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		// Save username in context for handlers
		ctx := context.WithValue(r.Context(), userContextKey, claims.Username)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetUserFromContext(r *http.Request) string {
	user, ok := r.Context().Value(userContextKey).(string)
	if !ok {
		return ""
	}
	return user
}
