package handlers

import (
	"auth-service/internal/service"
	"net/http"
	"strings"
)

type VerifyHandler struct {
	UserService service.UserService
}

func NewVerifyHandler(userService service.UserService) *VerifyHandler {
	return &VerifyHandler{
		UserService: userService,
	}
}

func (v *VerifyHandler) HandleVerify(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		w.WriteHeader(http.StatusUnauthorized) // 401, не 400
		return
	}

	const bearerPrefix = "Bearer "
	if !strings.HasPrefix(authHeader, bearerPrefix) {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	token := strings.TrimPrefix(authHeader, bearerPrefix)
	if token == "" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	newToken, err := v.UserService.RefreshToken(token)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Authorization", "Bearer "+newToken)
	w.WriteHeader(http.StatusOK)
}
