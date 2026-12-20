package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	Port                string
	DatabaseURL         string
	SecretKey           string
	CookieSecure        bool
	PublicBaseURL       string
	UpstreamBaseURL     string
	UpstreamRSSURL   string
	UpstreamProxy    string
	RateLimitRPS     float64
	NodeImageAPIBase    string
	NodeImageAPIKey     string
	UpdateRepo          string
	UpdateWebhookURL    string
	UpdateWebhookSecret string
	DevInMemoryStore    bool
}

// Load reads environment variables and applies sensible defaults.
func Load() (Config, error) {
	cfg := Config{
		Port:                envOr("PORT", "8080"),
		DatabaseURL:         strings.TrimSpace(os.Getenv("DATABASE_URL")),
		SecretKey:           strings.TrimSpace(os.Getenv("SECRET_KEY")),
		CookieSecure:        envBool("COOKIE_SECURE", true),
		PublicBaseURL:       strings.TrimRight(envOr("PUBLIC_BASE_URL", "https://nsrelay.example.com"), "/"),
		UpstreamBaseURL:     strings.TrimRight(envOr("UPSTREAM_BASE_URL", "https://www.nodeseek.com"), "/"),
		UpstreamRSSURL:   envOr("UPSTREAM_RSS_URL", "https://rss.nodeseek.com/"),
		UpstreamProxy:    strings.TrimSpace(os.Getenv("UPSTREAM_PROXY")),
		RateLimitRPS:     envFloat("RATE_LIMIT_RPS", 2.0),
		NodeImageAPIBase:    strings.TrimRight(envOr("NODEIMAGE_API_BASE", "https://api.nodeimage.com"), "/"),
		NodeImageAPIKey:     strings.TrimSpace(os.Getenv("NODEIMAGE_API_KEY")),
		UpdateRepo:          envOr("UPDATE_REPO", "wnnz/ns-relay"),
		UpdateWebhookURL:    strings.TrimSpace(os.Getenv("UPDATE_WEBHOOK_URL")),
		UpdateWebhookSecret: strings.TrimSpace(os.Getenv("UPDATE_WEBHOOK_SECRET")),
		DevInMemoryStore:    envBool("DEV_IN_MEMORY_STORE", false),
	}

	if !cfg.DevInMemoryStore && cfg.DatabaseURL == "" {
		return cfg, fmt.Errorf("DATABASE_URL is required (or set DEV_IN_MEMORY_STORE=true for local preview)")
	}
	if cfg.SecretKey == "" {
		if !cfg.DevInMemoryStore {
			return cfg, fmt.Errorf("SECRET_KEY is required to encrypt upstream credentials")
		}
		cfg.SecretKey = "dev-ephemeral-secret-key-do-not-use-in-prod"
	}
	if cfg.RateLimitRPS <= 0 {
		cfg.RateLimitRPS = 2.0
	}
	return cfg, nil
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func envFloat(key string, fallback float64) float64 {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return fallback
	}
	return f
}
