package main

import (
	"log"
	"net/http"

	"github.com/apiwatdev/go-rbac-playground/backend/internal/auth"
	"github.com/apiwatdev/go-rbac-playground/backend/internal/config"
	dbx "github.com/apiwatdev/go-rbac-playground/backend/internal/db"
	httpx "github.com/apiwatdev/go-rbac-playground/backend/internal/http"
	repositoryx "github.com/apiwatdev/go-rbac-playground/backend/internal/repository"
	servicex "github.com/apiwatdev/go-rbac-playground/backend/internal/service"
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

	if cfg.Env == "dev" {
		if err := dbx.AutoMigrate(db); err != nil {
			log.Fatalf("auto-migrate failed: %v", err)
		}
	}

	dbChecker, err := dbx.NewGormHealthCheck(db)
	if err != nil {
		log.Fatalf("failed to create database health check: %v", err)
	}

	userRepo := repositoryx.NewGormUserRepository(db)
	userService := servicex.NewUserService(userRepo)
	authSigner := auth.NewJWTSigner(cfg.JWTSecret)
	r := httpx.NewRouter(httpx.RouterDeps{
		JwtSigner:     authSigner,
		HealthHandler: httpx.NewHealthHandler(dbChecker),
		AuthHandler:   httpx.NewAuthHandler(userService, authSigner),
		UserHandler:   httpx.NewUserHandler(userService),
	})
	log.Println("env:", cfg.Env, "port:", cfg.Port)

	addr := ":" + cfg.Port
	log.Println("listening on", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
