package config

import (
	"os"
)

type Config struct {
	DatabaseURL   string
	PDOKAPIKey    string
	CBSAPIKey     string
	RVOAPIKey     string
	Environment   string
}

func Load() *Config {
	return &Config{
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://user:password@localhost:5432/buurtscan"),
		PDOKAPIKey:    getEnv("PDOK_API_KEY", ""),
		CBSAPIKey:     getEnv("CBS_API_KEY", ""),
		RVOAPIKey:     getEnv("RVO_API_KEY", ""),
		Environment:   getEnv("ENVIRONMENT", "development"),
	}
}

func getEnv(key, defaultVal string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultVal
}
