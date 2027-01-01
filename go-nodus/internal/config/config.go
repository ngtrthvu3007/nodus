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
	SMTP           SMTP
	OAuth          OAuth
}

// OAuth is the sign-in providers; one without a client ID is off. APIURL is this API's public URL, which providers
// send the browser back to.
type OAuth struct {
	APIURL string
	GitHub OAuthClient
	Google OAuthClient
	GitLab OAuthClient
}

type OAuthClient struct {
	ID     string
	Secret string
}

// SMTP is the server that sends one-time links. Host empty: emails are only written to the log (local development).
type SMTP struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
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

	smtpConfig := SMTP{
		Host:     getEnv("SMTP_HOST", ""),
		Port:     getEnv("SMTP_PORT", "587"),
		Username: getEnv("SMTP_USERNAME", ""),
		Password: getEnv("SMTP_PASSWORD", ""),
		From:     getEnv("SMTP_FROM", ""),
	}

	if smtpConfig.Host != "" && smtpConfig.From == "" {
		return Config{}, fmt.Errorf("SMTP_FROM is not set")
	}

	oauthConfig, err := loadOAuth()
	if err != nil {
		return Config{}, err
	}

	return Config{
		DatabaseURL:    databaseURL,
		Port:           getEnv("PORT", "8080"),
		AllowedOrigin:  allowedOrigin,
		TrustedProxies: splitList(getEnv("TRUSTED_PROXIES", "")),
		SMTP:           smtpConfig,
		OAuth:          oauthConfig,
	}, nil
}

func loadOAuth() (OAuth, error) {
	oauthConfig := OAuth{APIURL: strings.TrimRight(getEnv("API_URL", ""), "/")}

	clients := map[string]*OAuthClient{
		"GITHUB": &oauthConfig.GitHub,
		"GOOGLE": &oauthConfig.Google,
		"GITLAB": &oauthConfig.GitLab,
	}

	for name, client := range clients {
		client.ID = getEnv(name+"_CLIENT_ID", "")
		client.Secret = getEnv(name+"_CLIENT_SECRET", "")

		if client.ID == "" {
			continue
		}

		if client.Secret == "" {
			return OAuth{}, fmt.Errorf("%s_CLIENT_SECRET is not set", name)
		}

		if oauthConfig.APIURL == "" {
			return OAuth{}, fmt.Errorf("API_URL is not set (needed by %s_CLIENT_ID)", name)
		}
	}

	return oauthConfig, nil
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
