package handlers

import (
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleLogin_Success(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Finish()

	helper.SetupSuccessLogin("testuser", "testpass", "jwt-token-123")

	handler := NewAuthHandler(helper.UserService)

	req := httptest.NewRequest("POST", "/login", nil)
	req.SetBasicAuth("testuser", "testpass")
	rr := httptest.NewRecorder()

	handler.HandleLogin(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code, "should return 200 on success")

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Contains(t, rr.Header().Get("Authorization"), "Bearer jwt-token-123")
}

func TestHandleLogin_InvalidPassword(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Finish()

	helper.UserService.EXPECT().
		ValidateCredentials(gomock.Any(), "testuser", "wrongpass").
		Return(false, nil)

	handler := NewAuthHandler(helper.UserService)

	req := httptest.NewRequest("POST", "/login", nil)
	req.SetBasicAuth("testuser", "wrongpass")
	rr := httptest.NewRecorder()

	handler.HandleLogin(rr, req)

	assert.Equal(t, http.StatusUnauthorized, rr.Code, "should return 401 on invalid password")
	assert.Empty(t, rr.Header().Get("Authorization"), "should not have Authorization header on failure")
}

func TestHandleLogin_NoAuthHeader(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Finish()

	handler := NewAuthHandler(helper.UserService)

	// Запрос БЕЗ BasicAuth
	req := httptest.NewRequest("POST", "/login", nil)

	rr := httptest.NewRecorder()
	handler.HandleLogin(rr, req)

	assert.Equal(t, http.StatusUnauthorized, rr.Code, "should return 401 without auth header")
	assert.Equal(t, `Basic realm="restricted"`, rr.Header().Get("WWW-Authenticate"), "should set WWW-Authenticate header")
	assert.Empty(t, rr.Header().Get("Authorization"), "should not have Authorization header")
}

func TestHandleLogin_ServiceError(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Finish()

	// Настройка ошибки сервиса
	helper.UserService.EXPECT().
		ValidateCredentials(gomock.Any(), "testuser", "testpass").
		Return(false, assert.AnError)

	handler := NewAuthHandler(helper.UserService)

	req := httptest.NewRequest("POST", "/login", nil)
	req.SetBasicAuth("testuser", "testpass")
	rr := httptest.NewRecorder()

	handler.HandleLogin(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
}
