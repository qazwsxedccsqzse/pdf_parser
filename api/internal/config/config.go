package config

import (
	"os"
)

const (
	EnvDatabaseURL = "DATABASE_URL"
)

type Config struct {
	DatabaseURL string
}

func Load() *Config {
	return &Config{
		DatabaseURL: os.Getenv(EnvDatabaseURL),
	}
}
