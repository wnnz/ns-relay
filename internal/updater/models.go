package updater

import (
	"time"

	"github.com/wnnz/ns-relay/internal/version"
)

const (
	ModeBinary    = "binary"
	ModeWebhook   = "webhook"
	ModeContainer = "container"
)

// Config persists user-controlled update checking and auto-apply preferences.
type Config struct {
	Enabled          bool   `json:"enabled"`
	AutoApply        bool   `json:"autoApply"`
	NotifyNewRelease bool   `json:"notifyNewRelease"`
	IntervalHours    int    `json:"intervalHours"`
	LastNotifiedTag  string `json:"lastNotifiedTag,omitempty"`
}

// ReleaseInfo summarizes the latest release published on GitHub Releases.
type ReleaseInfo struct {
	Tag         string `json:"tag"`
	Name        string `json:"name"`
	Body        string `json:"body"`
	HTMLURL     string `json:"htmlUrl"`
	PublishedAt string `json:"publishedAt"`
	AssetName   string `json:"assetName,omitempty"`
	AssetURL    string `json:"assetUrl,omitempty"`
	ChecksumURL string `json:"checksumUrl,omitempty"`
	ImageRef    string `json:"imageRef"`
}

// Status is returned to the UI for displaying current and latest release details.
type Status struct {
	Current         version.Info `json:"current"`
	Repo            string       `json:"repo"`
	Mode            string       `json:"mode"`
	CanSelfApply    bool         `json:"canSelfApply"`
	UpdateAvailable bool         `json:"updateAvailable"`
	Latest          *ReleaseInfo `json:"latest,omitempty"`
	CheckedAt       string       `json:"checkedAt,omitempty"`
	LastError       string       `json:"lastError,omitempty"`
	Config          Config       `json:"config"`
}

// ApplyResult summarizes an executed update action.
type ApplyResult struct {
	Applied    bool   `json:"applied"`
	Mode       string `json:"mode"`
	Version    string `json:"version"`
	Restarting bool   `json:"restarting"`
	Message    string `json:"message"`
}

func defaultConfig() Config {
	return Config{
		Enabled:          true,
		AutoApply:        false,
		NotifyNewRelease: true,
		IntervalHours:    6,
	}
}

func normalizeConfig(c Config) Config {
	if c.IntervalHours < 1 {
		c.IntervalHours = 1
	}
	if c.IntervalHours > 168 {
		c.IntervalHours = 168
	}
	return c
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}
