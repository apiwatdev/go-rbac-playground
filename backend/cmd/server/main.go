package main

import (
	"log"
	"net/http"

	"github.com/apiwatdev/go-rbac-playground/backend/internal/config"
	dbx "github.com/apiwatdev/go-rbac-playground/backend/internal/db"
	httpx "github.com/apiwatdev/go-rbac-playground/backend/internal/http"
)

func main() {
	// Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := dbx.NewDB(cfg.DBURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	dbChecker, err := dbx.NewGormHealthCheck(db)
	if err != nil {
		log.Fatalf("failed to create database health check: %v", err)
	}

	r := httpx.NewRouter(httpx.RouterDeps{
		HealthHandler: httpx.NewHealthHandler(dbChecker),
	})
	log.Println("env:", cfg.Env, "port:", cfg.Port)

	addr := ":" + cfg.Port
	log.Println("listening on", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
