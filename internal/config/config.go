package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// Config holds runtime configuration loaded from environment variables or local .env.
type Config struct {
	Port                string
	StorageDriver       string
	DatabaseURL         string
	SQLitePath          string
	SecretKey           string
	AutoSecretKeyPath   string
	AutoLocalMode       bool
	OpenBrowser         bool
	CookieSecure        bool
	UpstreamBaseURL     string
	UpstreamRSSURL      string
	UpstreamProxy       string
	RateLimitRPS        float64
	NodeImageAPIBase    string
	NodeImageAPIKey     string
	UpdateRepo          string
	UpdateWebhookURL    string
	UpdateWebhookSecret string
	DevInMemoryStore    bool
}

// Load reads optional .env and environment variables, defaulting to an embedded SQLite DB when unconfigured.
func Load() (Config, error) {
	loadLocalDotEnv()

	cfg := Config{
		Port:                envOr("PORT", "8080"),
		DatabaseURL:         strings.TrimSpace(os.Getenv("DATABASE_URL")),
		SQLitePath:          strings.TrimSpace(os.Getenv("SQLITE_PATH")),
		SecretKey:           strings.TrimSpace(os.Getenv("SECRET_KEY")),
		UpstreamBaseURL:     strings.TrimRight(envOr("UPSTREAM_BASE_URL", "https://www.nodeseek.com"), "/"),
		UpstreamRSSURL:      envOr("UPSTREAM_RSS_URL", "https://rss.nodeseek.com/"),
		UpstreamProxy:       strings.TrimSpace(os.Getenv("UPSTREAM_PROXY")),
		RateLimitRPS:        envFloat("RATE_LIMIT_RPS", 2.0),
		NodeImageAPIBase:    strings.TrimRight(envOr("NODEIMAGE_API_BASE", "https://api.nodeimage.com"), "/"),
		NodeImageAPIKey:     strings.TrimSpace(os.Getenv("NODEIMAGE_API_KEY")),
		UpdateRepo:          envOr("UPDATE_REPO", "wnnz/ns-relay"),
		UpdateWebhookURL:    strings.TrimSpace(os.Getenv("UPDATE_WEBHOOK_URL")),
		UpdateWebhookSecret: strings.TrimSpace(os.Getenv("UPDATE_WEBHOOK_SECRET")),
		DevInMemoryStore:    envBool("DEV_IN_MEMORY_STORE", false),
	}

	resolveStorage(&cfg)

	defaultCookieSecure := cfg.StorageDriver == "postgres"
	cfg.CookieSecure = envBool("COOKIE_SECURE", defaultCookieSecure)
	cfg.OpenBrowser = envBool("OPEN_BROWSER", cfg.AutoLocalMode && runtime.GOOS == "windows")

	if cfg.SecretKey == "" {
		switch cfg.StorageDriver {
		case "memory":
			cfg.SecretKey = "dev-ephemeral-secret-key-do-not-use-in-prod"
		case "sqlite":
			key, keyPath, err := loadOrCreateSecretKey(cfg.SQLitePath)
			if err != nil {
				return cfg, err
			}
			cfg.SecretKey = key
			cfg.AutoSecretKeyPath = keyPath
		default:
			return cfg, fmt.Errorf("SECRET_KEY is required to encrypt upstream credentials")
		}
	}

	if cfg.RateLimitRPS <= 0 {
		cfg.RateLimitRPS = 2.0
	}
	return cfg, nil
}

func resolveStorage(cfg *Config) {
	if cfg.DevInMemoryStore {
		cfg.StorageDriver = "memory"
		return
	}
	if cfg.SQLitePath != "" {
		cfg.StorageDriver = "sqlite"
		cfg.SQLitePath = cleanSQLiteDSN(cfg.SQLitePath)
		return
	}
	if cfg.DatabaseURL != "" {
		if path, ok := parseSQLiteDatabaseURL(cfg.DatabaseURL); ok {
			cfg.StorageDriver = "sqlite"
			cfg.SQLitePath = path
			return
		}
		cfg.StorageDriver = "postgres"
		return
	}

	// Zero-config desktop / standalone mode: create SQLite DB beside executable automatically.
	cfg.StorageDriver = "sqlite"
	cfg.SQLitePath = filepath.Join(defaultDataDir(), "nsrelay.db")
	cfg.AutoLocalMode = true
}

func parseSQLiteDatabaseURL(raw string) (string, bool) {
	lower := strings.ToLower(strings.TrimSpace(raw))
	switch {
	case strings.HasPrefix(lower, "sqlite://"):
		return cleanSQLiteDSN(raw[len("sqlite://"):]), true
	case strings.HasPrefix(lower, "sqlite3://"):
		return cleanSQLiteDSN(raw[len("sqlite3://"):]), true
	case strings.HasPrefix(lower, "file:"):
		return strings.TrimSpace(raw), true
	case strings.HasSuffix(lower, ".db"), strings.HasSuffix(lower, ".sqlite"), strings.HasSuffix(lower, ".sqlite3"):
		return cleanSQLiteDSN(raw), true
	default:
		return "", false
	}
}

func cleanSQLiteDSN(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == ":memory:" || strings.HasPrefix(strings.ToLower(trimmed), "file:") {
		return trimmed
	}
	// Strip leading slash before Windows drive letters (e.g. sqlite:///C:/data/nsrelay.db -> C:/data/nsrelay.db).
	if len(trimmed) >= 3 && trimmed[0] == '/' && trimmed[2] == ':' {
		trimmed = trimmed[1:]
	}
	return filepath.Clean(trimmed)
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
