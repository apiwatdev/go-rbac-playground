package http

import (
	"net/http"

	"github.com/apiwatdev/go-rbac-playground/backend/internal/auth"
	"github.com/apiwatdev/go-rbac-playground/backend/internal/service"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	userService *service.UserService
	jwtSigner   *auth.JWTSigner
}

// -- DTOs ---
type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type refreshRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

func NewAuthHandler(userService *service.UserService, jwtSigner *auth.JWTSigner) *AuthHandler {
	return &AuthHandler{userService: userService, jwtSigner: jwtSigner}
}

func (h *AuthHandler) GoogleLogin(c *gin.Context) {

}

func (h *AuthHandler) Register(c *gin.Context) {

	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()

	user, err := h.userService.RegisterWithEmail(ctx, req.Email, req.Password, req.Name)
	if err != nil {
		if err == service.ErrUserAlreadyExists {
			c.JSON(http.StatusConflict, gin.H{"error": "user already exists"})
			return
		}
	}

	access, err := h.jwtSigner.SignAcess(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	refresh, err := h.jwtSigner.SignRefresh(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, loginResponse{
		AccessToken:  access,
		RefreshToken: refresh,
	})

}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()

	user, err := h.userService.AuthenticateWithEmail(ctx, req.Email, req.Password)
	if err != nil {
		if err == service.ErrInvalidCredential {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credential"})
			return
		}
	}

	access, err := h.jwtSigner.SignAcess(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	refresh, err := h.jwtSigner.SignRefresh(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, loginResponse{
		AccessToken:  access,
		RefreshToken: refresh,
	})

}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claims, err := h.jwtSigner.ParseRefresh(req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid refresh token"})
		return
	}

	ctx := c.Request.Context()

	user, err := h.userService.FindByID(ctx, uint(claims.UserID))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
		return
	}

	if user.RefreshTokenVersion != claims.TokenVersion {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "token has been revoked"})
		return
	}

	newAccess, err := h.jwtSigner.SignAcess(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate access token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"accessToken": newAccess,
	})
}
