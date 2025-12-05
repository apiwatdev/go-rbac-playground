package http

import (
	"context"
	"net/http"
	"time"

	"github.com/apiwatdev/go-rbac-playground/backend/internal/db"
	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	dbChecker db.HealthCheck
}

func NewHealthHandler(dbChecker db.HealthCheck) *HealthHandler {
	return &HealthHandler{dbChecker: dbChecker}
}

type healthResponse struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks"`
}

func (h *HealthHandler) HandleHealthCheck(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	checks := make(map[string]string)
	status := "ok"

	if h.dbChecker != nil {
		if err := h.dbChecker.HealthCheck(ctx); err != nil {
			checks["db"] = "error: " + err.Error()
			status = "degraded"
		} else {
			checks["db"] = "ok"
		}
	} else {
		checks["db"] = "not_configured"
	}

	c.JSON(http.StatusOK, healthResponse{
		Status: status,
		Checks: checks,
	})
}
