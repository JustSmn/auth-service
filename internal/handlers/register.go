package handlers

import (
	"errors"
	"github.com/JustSmn/auth-service/internal/service"
	"net/http"
)

var (
	ErrUserAlreadyExists = errors.New("user already exists")
)

type RegisterHandler struct {
	UserService service.UserService
}

func NewRegisterHandler(userService service.UserService) *RegisterHandler {
	return &RegisterHandler{
		UserService: userService,
	}
}

func (reg *RegisterHandler) HandleRegister(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username, password, ok := r.BasicAuth()
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	if username == "" || password == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err := reg.UserService.CreateUser(ctx, username, password)
	if err != nil {
		if errors.Is(err, ErrUserAlreadyExists) {
			w.WriteHeader(http.StatusConflict)
		} else {
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusCreated)

}
