package main

import (
	"log"

	"github.com/apiwatdev/go-rbac-playground/backend/internal/config"
)

func main() {
	// Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	log.Println("env:", cfg.Env, "port:", cfg.Port)
}
