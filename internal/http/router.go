package http

import (
	"github.com/julienschmidt/httprouter"
	"github.com/wingo-bingo/streaming/internal/app"
	"github.com/wingo-bingo/streaming/internal/http/handlers"
	"net/http"
)

// NewRouter initializes all routes and returns the router
func NewRouter(a *app.Application) http.Handler {
	router := httprouter.New()

	// Initialize handlers with access to Application
	authHandler := handlers.NewAuthHandler(a)

	// Auth routes
	router.HandlerFunc(http.MethodPost, "/signup", authHandler.SignupUserHandler)
	router.HandlerFunc(http.MethodPost, "/verify", authHandler.VerifyAndRegisterUserHandler)
	// router.HandlerFunc(http.MethodPost, "/verify", authHandler.VerifyUserHandler)

	// User routes
	// router.HandlerFunc(http.MethodGet, "/users/:id", userHandler.GetUserHandler)

	// Health check
	// router.HandlerFunc(http.MethodGet, "/health", userHandler.HealthCheckHandler)

	return router
}
