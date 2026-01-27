package handlers

import (
	"encoding/json"
	"github.com/JustSmn/auth-service/internal/service"
	"net/http"
	"strings"
)

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token,omitempty"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
}

type VerifyHandler struct {
	UserService service.UserService
}

func NewVerifyHandler(userService service.UserService) *VerifyHandler {
	return &VerifyHandler{
		UserService: userService,
	}
}

func (v *VerifyHandler) HandleVerify(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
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

	newToken, err := v.UserService.RefreshToken(ctx, token)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	response := TokenResponse{
		AccessToken: newToken,
		TokenType:   "Bearer",
		ExpiresIn:   3600,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
