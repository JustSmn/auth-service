package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrTokenExpired = errors.New("token expired")
)

type mockUsersService struct {
	validateCredentialsFunc func(username, password string) (bool, error)
	generateTokenFunc       func(username string) (string, error)
	refreshTokenFunc        func(token string) (string, error)
}

func (m *mockUsersService) ValidateCredentials(username, password string) (bool, error) {
	if m.validateCredentialsFunc != nil {
		return m.validateCredentialsFunc(username, password)
	}
	return false, nil
}

func (m *mockUsersService) GenerateToken(username string) (string, error) {
	if m.generateTokenFunc != nil {
		return m.generateTokenFunc(username)
	}
	return "", nil
}

func (m *mockUsersService) RefreshToken(token string) (string, error) {
	if m.refreshTokenFunc != nil {
		return m.refreshTokenFunc(token)
	}
	return "", nil
}

func TestHandleVerify_Success(t *testing.T) {
	mock := &mockUserService{
		refreshTokenFunc: func(token string) (string, error) {
			return "new-token-123", nil
		},
	}

	handler := NewVerifyHandler(mock)
	req := httptest.NewRequest("GET", "/verify", nil)
	req.Header.Set("Authorization", "Bearer old-token")

	rr := httptest.NewRecorder()
	handler.HandleVerify(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}

	if rr.Header().Get("Authorization") != "Bearer new-token-123" {
		t.Errorf("wrong token in header")
	}
}

func TestHandleVerify_NoAuthHeader(t *testing.T) {
	mock := &mockUserService{}
	handler := NewVerifyHandler(mock)
	req := httptest.NewRequest("GET", "/verify", nil)

	rr := httptest.NewRecorder()
	handler.HandleVerify(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rr.Code)
	}
}

func TestHandleVerify_WrongPrefix(t *testing.T) {
	mock := &mockUserService{}
	handler := NewVerifyHandler(mock)
	req := httptest.NewRequest("GET", "/verify", nil)
	req.Header.Set("Authorization", "Token abc")

	rr := httptest.NewRecorder()
	handler.HandleVerify(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rr.Code)
	}
}

func TestHandleVerify_EmptyToken(t *testing.T) {
	mock := &mockUserService{}
	handler := NewVerifyHandler(mock)
	req := httptest.NewRequest("GET", "/verify", nil)
	req.Header.Set("Authorization", "Bearer ")

	rr := httptest.NewRecorder()
	handler.HandleVerify(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rr.Code)
	}
}

func TestHandleVerify_ServiceError(t *testing.T) {
	mock := &mockUserService{
		refreshTokenFunc: func(token string) (string, error) {
			return "", ErrInvalidToken
		},
	}

	handler := NewVerifyHandler(mock)
	req := httptest.NewRequest("GET", "/verify", nil)
	req.Header.Set("Authorization", "Bearer bad-token")

	rr := httptest.NewRecorder()
	handler.HandleVerify(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rr.Code)
	}
}

func TestHandleVerify_ExpiredToken(t *testing.T) {
	mock := &mockUserService{
		refreshTokenFunc: func(token string) (string, error) {
			return "", ErrTokenExpired
		},
	}

	handler := NewVerifyHandler(mock)
	req := httptest.NewRequest("GET", "/verify", nil)
	req.Header.Set("Authorization", "Bearer expired-token")

	rr := httptest.NewRecorder()
	handler.HandleVerify(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rr.Code)
	}
}
