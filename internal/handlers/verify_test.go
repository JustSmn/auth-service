package handlers

import (
	"encoding/json"
	"errors"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"net/http"
	"net/http/httptest"
	"testing"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrTokenExpired = errors.New("token expired")
)

func TestHandleVerify_Success(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Finish()

	helper.UserService.EXPECT().
		RefreshToken(gomock.Any(), "old-token").
		Return("new-token-123", nil)

	handler := NewVerifyHandler(helper.UserService)

	req := httptest.NewRequest("GET", "/verify", nil)
	req.Header.Set("Authorization", "Bearer old-token")
	rr := httptest.NewRecorder()

	handler.HandleVerify(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code, "should return 200 on success")
	assert.Equal(t, "application/json", rr.Header().Get("Content-Type"), "should return JSON")

	// Парсим JSON ответ
	var response map[string]interface{}
	err := json.Unmarshal(rr.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "new-token-123", response["access_token"])
	assert.Equal(t, "Bearer", response["token_type"])
}

func TestHandleVerify_NoAuthHeader(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Finish()

	handler := NewVerifyHandler(helper.UserService)

	req := httptest.NewRequest("GET", "/verify", nil)
	rr := httptest.NewRecorder()
	handler.HandleVerify(rr, req)

	assert.Equal(t, http.StatusUnauthorized, rr.Code, "should return 401 without auth header")
}

func TestHandleVerify_WrongPrefix(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Finish()

	handler := NewVerifyHandler(helper.UserService)

	req := httptest.NewRequest("GET", "/verify", nil)
	req.Header.Set("Authorization", "Token abc")
	rr := httptest.NewRecorder()

	handler.HandleVerify(rr, req)

	assert.Equal(t, http.StatusUnauthorized, rr.Code, "should return 401 with wrong auth prefix")
}

func TestHandleVerify_EmptyToken(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Finish()

	handler := NewVerifyHandler(helper.UserService)

	req := httptest.NewRequest("GET", "/verify", nil)
	req.Header.Set("Authorization", "Bearer ")
	rr := httptest.NewRecorder()

	handler.HandleVerify(rr, req)

	assert.Equal(t, http.StatusUnauthorized, rr.Code, "should return 401 with empty token")
}

func TestHandleVerify_ServiceError(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Finish()

	helper.UserService.EXPECT().
		RefreshToken(gomock.Any(), "bad-token").
		Return("", ErrInvalidToken)

	handler := NewVerifyHandler(helper.UserService)

	req := httptest.NewRequest("GET", "/verify", nil)
	req.Header.Set("Authorization", "Bearer bad-token")
	rr := httptest.NewRecorder()

	handler.HandleVerify(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code, "should return 500 on service error")
}

func TestHandleVerify_ExpiredToken(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Finish()

	helper.UserService.EXPECT().
		RefreshToken(gomock.Any(), "expired-token").
		Return("", ErrTokenExpired)

	handler := NewVerifyHandler(helper.UserService)

	req := httptest.NewRequest("GET", "/verify", nil)
	req.Header.Set("Authorization", "Bearer expired-token")
	rr := httptest.NewRecorder()

	handler.HandleVerify(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code, "should return 500 on expired token")
}
