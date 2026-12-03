package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds runtime settings loaded from the environment.
type Config struct {
	Port          string
	DatabaseURL   string
	AutoMigrate   bool
	HealthTimeout time.Duration
}

// Load reads configuration from environment variables and applies safe
// development defaults. Production values are supplied by the hosting platform.
func Load() Config {
	return Config{
		Port:          env("PORT", "8080"),
		DatabaseURL:   env("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/calendar?sslmode=disable"),
		AutoMigrate:   envBool("AUTO_MIGRATE", true),
		HealthTimeout: 2 * time.Second,
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}
