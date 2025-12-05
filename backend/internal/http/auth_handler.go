package http

import (
	"github.com/apiwatdev/go-rbac-playground/backend/internal/service"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	userService *service.UserService
}

func NewAuthHandler(userService *service.UserService) *AuthHandler {
	return &AuthHandler{userService: userService}
}

func (h *AuthHandler) GoogleLogin(c *gin.Context) {

}
