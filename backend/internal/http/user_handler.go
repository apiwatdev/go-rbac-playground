package http

import (
	"net/http"

	"github.com/apiwatdev/go-rbac-playground/backend/internal/rbac"
	"github.com/apiwatdev/go-rbac-playground/backend/internal/service"
	"github.com/gin-gonic/gin"
)

type userResponse struct {
	ID    uint   `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) Me(c *gin.Context) {
	claims := rbac.MustGetAccessClaims(c)

	user, err := h.userService.FindByID(c.Request.Context(), uint(claims.UserID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, userResponse{
		ID:    user.ID,
		Email: user.Email,
		Name:  user.Name,
		Role:  user.Role,
	})
}
