package config

import (
	"os"
	"time"
)

const (
	EnvDatabaseURL = "DATABASE_URL"
	EnvJWTSecret   = "JWT_SECRET"
	EnvJWTExpiry   = "JWT_EXPIRY"

	DefaultJWTExpiry = 24 * time.Hour
)

type Config struct {
	DatabaseURL string
	JWTSecret   string
	JWTExpiry   time.Duration
}

func Load() *Config {
	expiry := DefaultJWTExpiry
	if s := os.Getenv(EnvJWTExpiry); s != "" {
		if d, err := time.ParseDuration(s); err == nil && d > 0 {
			expiry = d
		}
	}
	return &Config{
		DatabaseURL: os.Getenv(EnvDatabaseURL),
		JWTSecret:   os.Getenv(EnvJWTSecret),
		JWTExpiry:   expiry,
	}
}
