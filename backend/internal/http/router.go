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

	return r
}
