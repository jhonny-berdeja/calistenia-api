package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	HTTPAddr    string
	DatabaseURL string
	JWTSecret   string
}

const minJWTSecretLen = 32

func Load() (Config, error) {
	var missing []string

	get := func(key string) string {
		value := os.Getenv(key)
		if value == "" {
			missing = append(missing, key)
		}
		return value
	}

	cfg := Config{
		HTTPAddr:    get("HTTP_ADDR"),
		DatabaseURL: get("DATABASE_URL"),
		JWTSecret:   get("JWT_SECRET"),
	}

	if len(missing) > 0 {
		return Config{}, fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}

	if len(cfg.JWTSecret) < minJWTSecretLen {
		return Config{}, fmt.Errorf("JWT_SECRET must be at least %d characters long", minJWTSecretLen)
	}

	return cfg, nil
}
