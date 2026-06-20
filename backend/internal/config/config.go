// Package config loads runtime configuration from environment variables.
package config

import (
	"os"
	"strings"
)

// Config holds all runtime settings for the backend service.
type Config struct {
	Port        string
	DatabaseURL string
	CORSOrigins []string
}

// Load reads configuration from the environment, applying defaults suitable for
// local development.
func Load() Config {
	c := Config{
		Port:        getenv("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}
	origins := getenv("CORS_ORIGINS", "http://localhost:5173")
	for _, o := range strings.Split(origins, ",") {
		if o = strings.TrimSpace(o); o != "" {
			c.CORSOrigins = append(c.CORSOrigins, o)
		}
	}
	return c
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
