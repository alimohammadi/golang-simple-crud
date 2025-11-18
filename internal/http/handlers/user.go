package handlers

import (
	"net/http"

	"github.com/wingo-bingo/streaming/internal/app"
)

type UserHandler struct {
	App *app.Application
}

func NewUserHandler(a *app.Application) *UserHandler {
	return &UserHandler{App: a}
}

func (a *UserHandler) UsernameUniqueChecker(w http.ResponseWriter, r *http.Request) {
	
}
