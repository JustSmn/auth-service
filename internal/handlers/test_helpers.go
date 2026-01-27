package handlers

import (
	"github.com/JustSmn/auth-service/internal/service"
	"go.uber.org/mock/gomock"
	"testing"
)

// Общие для тестов зависимости
type TestHelper struct {
	Ctrl        *gomock.Controller
	UserService *service.MockUserService
}

func NewTestHelper(t *testing.T) *TestHelper {
	ctrl := gomock.NewController(t)

	return &TestHelper{
		Ctrl:        ctrl,
		UserService: service.NewMockUserService(ctrl),
	}
}

func (h *TestHelper) Finish() {
	h.Ctrl.Finish()
}

func (h *TestHelper) SetupSuccessLogin(username, password, token string) {
	h.UserService.EXPECT().
		ValidateCredentials(gomock.Any(), username, password).
		Return(true, nil)

	h.UserService.EXPECT().
		GenerateToken(gomock.Any(), username).
		Return(token, nil)
}

func (h *TestHelper) SetupFailedLogin(username, password, token string) {
	h.UserService.EXPECT().
		ValidateCredentials(gomock.Any(), username, password).
		Return(false, nil)
}
