// Package config provides configuration loading from environment variables
// for the cloudflareddns Dynamic DNS updater.
package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Config holds all configuration for the Dynamic DNS updater.
type Config struct {
	// APIToken is the Cloudflare API token with DNS:Edit permission (required).
	APIToken string

	// ZoneID is the Cloudflare zone ID for the target domain (required).
	ZoneID string

	// RecordNames is the list of DNS record names to keep updated (required).
	RecordNames []string

	// RecordType is the DNS record type: "A", "AAAA", or "A,AAAA" (default "A").
	RecordType string

	// Interval is the duration between update checks (default 30 minutes).
	Interval time.Duration

	// IPProvider is the URL of the service that returns the public IP as plain text.
	IPProvider string
}

// Load reads configuration from environment variables, validates required
// fields, applies defaults, and returns a Config or an error.
func Load() (*Config, error) {
	cfg := &Config{
		APIToken:  os.Getenv("CLOUDFLARE_API_TOKEN"),
		ZoneID:    os.Getenv("ZONE_ID"),
		IPProvider: getEnvOrDefault("IP_PROVIDER", "https://api64.ipify.org"),
	}

	// Parse and validate record names
	rawNames := os.Getenv("RECORD_NAMES")
	if rawNames == "" {
		return nil, fmt.Errorf("RECORD_NAMES is required")
	}
	names := strings.Split(rawNames, ",")
	var cleanNames []string
	for _, n := range names {
		trimmed := strings.TrimSpace(n)
		if trimmed != "" {
			cleanNames = append(cleanNames, trimmed)
		}
	}
	if len(cleanNames) == 0 {
		return nil, fmt.Errorf("RECORD_NAMES must contain at least one non-empty record name")
	}
	cfg.RecordNames = cleanNames

	// Parse record type with default
	cfg.RecordType = getEnvOrDefault("RECORD_TYPE", "A")
	if !isValidRecordType(cfg.RecordType) {
		return nil, fmt.Errorf("invalid RECORD_TYPE %q: must be one of \"A\", \"AAAA\", \"A,AAAA\"", cfg.RecordType)
	}

	// Parse interval with default
	rawInterval := getEnvOrDefault("INTERVAL", "30m")
	interval, err := time.ParseDuration(rawInterval)
	if err != nil {
		return nil, fmt.Errorf("invalid INTERVAL %q: %w", rawInterval, err)
	}
	if interval <= 0 {
		return nil, fmt.Errorf("INTERVAL must be positive, got %v", interval)
	}
	cfg.Interval = interval

	// Validate required fields
	if cfg.APIToken == "" {
		return nil, fmt.Errorf("CLOUDFLARE_API_TOKEN is required")
	}
	if cfg.ZoneID == "" {
		return nil, fmt.Errorf("ZONE_ID is required")
	}

	return cfg, nil
}

// ExpandedRecordTypes parses the RecordType field (e.g. "A,AAAA") into a slice
// of individual record types ("A", "AAAA").
func (c *Config) ExpandedRecordTypes() []string {
	return strings.Split(c.RecordType, ",")
}

// getEnvOrDefault returns the environment variable value or the given default.
func getEnvOrDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

// isValidRecordType checks that the record type string is a recognised value.
func isValidRecordType(t string) bool {
	switch t {
	case "A", "AAAA", "A,AAAA":
		return true
	default:
		return false
	}
}
