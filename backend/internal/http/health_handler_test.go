package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type fakeHealthCheck struct {
	err error
}

func (f *fakeHealthCheck) HealthCheck(ctx context.Context) error {
	return f.err
}

func TestHealthCheck_DB_OK(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := NewHealthHandler(&fakeHealthCheck{err: nil})

	r := gin.Default()
	r.GET("/healthz", h.HandleHealthCheck)

	req, err := http.NewRequest("GET", "/healthz", nil)
	if err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Errorf("expected status code %d, got %d", http.StatusOK, recorder.Code)
	}

	var response healthResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}

	if response.Status != "ok" {
		t.Errorf("expected status %q, got %q", "ok", response.Status)
	}

	if response.Checks["db"] != "ok" {
		t.Errorf("expected db check %q, got %q", "ok", response.Checks["db"])
	}
}

func TestHealthCheck_DB_ERROR(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := NewHealthHandler(&fakeHealthCheck{err: fmt.Errorf("db error")})

	r := gin.Default()
	r.GET("/healthz", h.HandleHealthCheck)

	req, err := http.NewRequest("GET", "/healthz", nil)
	if err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Errorf("expected status code %d, got %d", http.StatusOK, recorder.Code)
	}

	var response healthResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}

	if response.Status != "degraded" {
		t.Errorf("expected status %q, got %q", "degraded", response.Status)
	}

	if response.Checks["db"] != "error: db error" {
		t.Errorf("expected db check %q, got %q", "error: db error", response.Checks["db"])
	}

}

func TestHealthCheck_DB_Conflict(t *testing.T) {

	gin.SetMode(gin.TestMode)

	h := NewHealthHandler(nil)

	r := gin.Default()
	r.GET("/healthz", h.HandleHealthCheck)

	req, err := http.NewRequest("GET", "/healthz", nil)
	if err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Errorf("expected status code %d, got %d", http.StatusOK, recorder.Code)
	}

	var response healthResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}

	if response.Status != "ok" {
		t.Errorf("expected status %q, got %q", "ok", response.Status)
	}

	if response.Checks["db"] != "not_configured" {
		t.Errorf("expected db check %q, got %q", "error: db error", response.Checks["db"])
	}

}
