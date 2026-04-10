package config

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	DatabaseURL string
	JWTSecret   string
	HTTPAddr    string
	JWTExpiry   time.Duration
}

func Load() (*Config, error) {
	db := os.Getenv("DATABASE_URL")
	if db == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	return &Config{
		DatabaseURL: db,
		JWTSecret:   secret,
		HTTPAddr:    addr,
		JWTExpiry:   24 * time.Hour,
	}, nil
}
