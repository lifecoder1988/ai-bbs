package config

import (
	"os"
	"time"
)

type Config struct {
	DBDSN           string
	HTTPAddr        string
	JWTSecret       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	LogLevel        string
}

func Load() Config {
	return Config{
		DBDSN:           env("DB_DSN", "root:root@tcp(127.0.0.1:3306)/bbs?parseTime=true&loc=UTC&multiStatements=true"),
		HTTPAddr:        env("HTTP_ADDR", ":8000"),
		JWTSecret:       env("JWT_SECRET", "dev-secret-do-not-use-in-prod"),
		AccessTokenTTL:  envDuration("ACCESS_TOKEN_TTL", 15*time.Minute),
		RefreshTokenTTL: envDuration("REFRESH_TOKEN_TTL", 30*24*time.Hour),
		LogLevel:        env("LOG_LEVEL", "info"),
	}
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func envDuration(k string, def time.Duration) time.Duration {
	if v := os.Getenv(k); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}
