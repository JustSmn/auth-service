package handlers

import (
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleRegister_Success(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Finish()

	// успешное создание нового юзера
	helper.UserService.EXPECT().
		CreateUser(gomock.Any(), "newtestuser", "12345").
		Return(nil)

	handler := NewRegisterHandler(helper.UserService)

	req := httptest.NewRequest("POSt", "/register", nil)
	req.SetBasicAuth("newtestuser", "12345")
	rr := httptest.NewRecorder()

	handler.HandleRegister(rr, req)

	assert.Equal(t, http.StatusCreated, rr.Code)
}

func TestHandleRegister_UserExists(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Finish()

	helper.UserService.EXPECT().
		CreateUser(gomock.Any(), "existinguser", "12345").
		Return(ErrUserAlreadyExists)

	handler := NewRegisterHandler(helper.UserService)

	req := httptest.NewRequest("POST", "/register", nil)
	req.SetBasicAuth("existinguser", "12345")
	rr := httptest.NewRecorder()

	handler.HandleRegister(rr, req)

	assert.Equal(t, http.StatusConflict, rr.Code)
}
