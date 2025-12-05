package http

import "github.com/gin-gonic/gin"

type RouterDeps struct {
	HealthHandler *HealthHandler
}

func NewRouter(deps RouterDeps) *gin.Engine {
	r := gin.Default()

	r.GET("/healthz", deps.HealthHandler.HandleHealthCheck)

	return r
}
