package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL   string
	Port          string
	AllowedOrigin string
	// Reverse proxies (IPs or CIDRs) whose X-Forwarded-For is believed. Empty: none, the connection's IP is used.
	TrustedProxies []string
}

func Load() (Config, error) {
	_ = godotenv.Load()

	databaseURL, ok := os.LookupEnv("DATABASE_URL")
	if !ok || databaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is not set")
	}

	allowedOrigin, ok := os.LookupEnv("ALLOWED_ORIGIN")
	if !ok || allowedOrigin == "" {
		return Config{}, fmt.Errorf("ALLOWED_ORIGIN is not set")
	}

	return Config{
		DatabaseURL:    databaseURL,
		Port:           getEnv("PORT", "8080"),
		AllowedOrigin:  allowedOrigin,
		TrustedProxies: splitList(getEnv("TRUSTED_PROXIES", "")),
	}, nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

// splitList reads "a, b,c" as [a b c]; an empty value is an empty list.
func splitList(value string) []string {
	var items []string
	for _, item := range strings.Split(value, ",") {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			items = append(items, trimmed)
		}
	}

	return items
}
