package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type mockUserService struct {
	validateCredentialsFunc func(username, password string) (bool, error)
	generateTokenFunc       func(username string) (string, error)
	refreshTokenFunc        func(token string) (string, error)
}

func (m *mockUserService) ValidateCredentials(username, password string) (bool, error) {
	if m.validateCredentialsFunc != nil {
		return m.validateCredentialsFunc(username, password)
	}
	return true, nil
}

func (m *mockUserService) GenerateToken(username string) (string, error) {
	if m.generateTokenFunc != nil {
		return m.generateTokenFunc(username)
	}
	return "mock-token-" + username, nil
}

func (m *mockUserService) RefreshToken(token string) (string, error) {
	if m.refreshTokenFunc != nil {
		return m.refreshTokenFunc(token)
	}
	return "new-mock-token", nil
}

func TestHandleLogin_Succes(t *testing.T) {
	mockService := &mockUserService{
		validateCredentialsFunc: func(username, password string) (bool, error) {
			return username == "testuser" && password == "testpass", nil
		},
		generateTokenFunc: func(username string) (string, error) {
			return "jwt-token-for-" + username, nil
		},
	}

	handler := NewAuthHandler(mockService)

	req := httptest.NewRequest("POST", "/login", nil)
	req.SetBasicAuth("testuser", "testpass")

	rr := httptest.NewRecorder()

	handler.HandleLogin(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}

	authHeader := rr.Header().Get("Authorization")
	expectedHeader := "Bearer jwt-token-for-testuser"
	if authHeader != expectedHeader {
		t.Errorf("expected header '%s', got '%s'", expectedHeader, authHeader)
	}
}

func TestHandleLogin_InvalidPassword(t *testing.T) {
	mockService := &mockUserService{
		validateCredentialsFunc: func(username, password string) (bool, error) {
			return false, nil
		},
	}

	handler := NewAuthHandler(mockService)

	req := httptest.NewRequest("POST", "/login", nil)
	req.SetBasicAuth("testuser", "wrongpass")

	rr := httptest.NewRecorder()
	handler.HandleLogin(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", rr.Code)
	}

	if rr.Header().Get("Authorization") != "" {
		t.Errorf("expected no Authorization header on failure")
	}
}

func TestHandleLogin_NoAuthHeader(t *testing.T) {
	mockService := &mockUserService{}
	handler := NewAuthHandler(mockService)

	// Запрос БЕЗ BasicAuth
	req := httptest.NewRequest("POST", "/login", nil)

	rr := httptest.NewRecorder()
	handler.HandleLogin(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", rr.Code)
	}

	// Должен быть WWW-Authenticate заголовок
	wwwAuth := rr.Header().Get("WWW-Authenticate")
	if wwwAuth == "" {
		t.Errorf("expected WWW-Authenticate header")
	}
}
