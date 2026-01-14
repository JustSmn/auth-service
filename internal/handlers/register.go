package handlers

import (
	"auth-service/internal/service"
	"net/http"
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
	username, password, ok := r.BasicAuth()
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	if username == "" || password == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err := reg.UserService.CreateUser(username, password)
	if err != nil {
		if err.Error() == "user already exists" {
			w.WriteHeader(http.StatusConflict)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)

}
