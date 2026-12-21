package config

import (
	"fmt"
	"os"
	"strings"
)

// Config holds every setting the application reads from the environment.
type Config struct {
	HTTPAddr    string
	DatabaseURL string
	JWTSecret   string
}

// minJWTSecretLen is the shortest secret accepted to sign HS256 tokens.
const minJWTSecretLen = 32

// Load reads the environment variables. All of them are required:
// if any is missing or empty, it returns an error listing every missing one.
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
