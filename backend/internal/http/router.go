package http

import (
	"github.com/apiwatdev/go-rbac-playground/backend/internal/auth"
	"github.com/gin-gonic/gin"
)

type RouterDeps struct {
	JwtSigner     *auth.JWTSigner
	HealthHandler *HealthHandler
	AuthHandler   *AuthHandler
	UserHandler   *UserHandler
}

func NewRouter(deps RouterDeps) *gin.Engine {
	r := gin.Default()

	r.GET("/healthz", deps.HealthHandler.HandleHealthCheck)

	r.POST("/auth/google", deps.AuthHandler.GoogleLogin)
	r.POST("/auth/login", deps.AuthHandler.Login)
	r.POST("/auth/register", deps.AuthHandler.Register)
	r.POST("/auth/refresh", deps.AuthHandler.Refresh)

	apiv1 := r.Group("/api/v1")
	apiv1.Use(auth.AuthMiddleware(deps.JwtSigner))
	{
		apiv1.GET("/users/me", deps.UserHandler.Me)
	}

	return r
}
