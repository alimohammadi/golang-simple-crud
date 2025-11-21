package handlers

import (
	"fmt"
	"net/http"

	"github.com/wingo-bingo/streaming/internal/app"
)

type UserHandler struct {
	App *app.Application
}

func NewUserHandler(a *app.Application) *UserHandler {
	return &UserHandler{App: a}
}

func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	// Extract username from context (set by middleware)
	username, ok := r.Context().Value("username").(string)

	if !ok || username == "" {
		h.App.ErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Fetch user from database
	user, err := h.App.Models.User.GetByUsername(username)
	if err != nil {
		fmt.Printf("errrrr", err)
		h.App.ErrorResponse(w, http.StatusInternalServerError, "Failed to fetch user")
		return
	}

	// Hide password, never return it
	user.Password = ""

	// Return profile JSON
	h.App.WriteJSON(w, http.StatusOK, app.Envelope{
		"success": true,
		"data": user,
	}, nil)
}
