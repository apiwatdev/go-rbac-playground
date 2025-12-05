package config

import (
	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

type Config struct {
	Env       string `env:"APP_ENV"`
	Port      string `env:"APP_PORT"`
	DBURL     string `env:"DB_URL"`
	JWTSecret string `env:"APP_JWT_SECRET"`
}

func Load() (*Config, error) {

	_ = godotenv.Load()

	cfg := &Config{}
	err := env.Parse(cfg)
	if err != nil {
		return nil, err
	}
	return cfg, nil
}
