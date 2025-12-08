package http

import "github.com/gin-gonic/gin"

type RouterDeps struct {
	HealthHandler *HealthHandler
	AuthHandler   *AuthHandler
}

func NewRouter(deps RouterDeps) *gin.Engine {
	r := gin.Default()

	r.GET("/healthz", deps.HealthHandler.HandleHealthCheck)

	r.POST("/auth/google", deps.AuthHandler.GoogleLogin)
	r.POST("/auth/login", deps.AuthHandler.Login)
	r.POST("/auth/register", deps.AuthHandler.Register)
	r.POST("/auth/refresh", deps.AuthHandler.Refresh)

	return r
}
