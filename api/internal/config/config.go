package config

import (
	"os"
	"strconv"
	"time"
)

const (
	EnvDatabaseURL      = "DATABASE_URL"
	EnvJWTSecret        = "JWT_SECRET"
	EnvJWTExpiry        = "JWT_EXPIRY"
	EnvDataRoot         = "DATA_ROOT"
	EnvMaxFileSizeMB    = "MAX_FILE_SIZE_MB"
	EnvParserScriptPath = "PARSER_SCRIPT_PATH"
	EnvParserPython     = "PARSER_PYTHON"
	EnvCORSOrigin       = "CORS_ORIGIN"

	DefaultJWTExpiry    = 24 * time.Hour
	DefaultDataRoot     = "public"
	DefaultParserPython = "python3"
	DefaultCORSOrigin   = "http://localhost:3000"
)

type Config struct {
	DatabaseURL      string
	JWTSecret        string
	JWTExpiry        time.Duration
	DataRoot         string
	MaxFileSizeMB    int
	ParserScriptPath string
	ParserPython     string
	CORSOrigin       string
}

func Load() *Config {
	expiry := DefaultJWTExpiry
	if s := os.Getenv(EnvJWTExpiry); s != "" {
		if d, err := time.ParseDuration(s); err == nil && d > 0 {
			expiry = d
		}
	}
	maxMB := 0
	if s := os.Getenv(EnvMaxFileSizeMB); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n >= 0 {
			maxMB = n
		}
	}
	dataRoot := os.Getenv(EnvDataRoot)
	if dataRoot == "" {
		dataRoot = DefaultDataRoot
	}
	parserPython := os.Getenv(EnvParserPython)
	if parserPython == "" {
		parserPython = DefaultParserPython
	}
	corsOrigin := os.Getenv(EnvCORSOrigin)
	if corsOrigin == "" {
		corsOrigin = DefaultCORSOrigin
	}
	return &Config{
		DatabaseURL:      os.Getenv(EnvDatabaseURL),
		JWTSecret:        os.Getenv(EnvJWTSecret),
		JWTExpiry:        expiry,
		DataRoot:         dataRoot,
		MaxFileSizeMB:    maxMB,
		ParserScriptPath: os.Getenv(EnvParserScriptPath),
		ParserPython:     parserPython,
		CORSOrigin:       corsOrigin,
	}
}
