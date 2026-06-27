package config

import (
	"os"
	"testing"
	"time"
)

// configEnvVars lists all environment variable names read by the config package.
var configEnvVars = []string{
	"CLOUDFLARE_API_TOKEN",
	"ZONE_ID",
	"RECORD_NAMES",
	"RECORD_TYPE",
	"INTERVAL",
	"IP_PROVIDER",
}

// clearEnv unsets all config-related environment variables so that tests
// start from a known-clean state.
func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range configEnvVars {
		os.Unsetenv(k)
	}
}

// setTestEnv sets environment variables for the duration of a test.
func setTestEnv(t *testing.T, kv map[string]string) {
	t.Helper()
	for k, v := range kv {
		os.Setenv(k, v)
	}
	t.Cleanup(func() {
		for k := range kv {
			os.Unsetenv(k)
		}
	})
}

func TestLoadDefaults(t *testing.T) {
	clearEnv(t)
	setTestEnv(t, map[string]string{
		"CLOUDFLARE_API_TOKEN": "test-token",
		"ZONE_ID":              "test-zone",
		"RECORD_NAMES":         "home.example.com",
	})

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.APIToken != "test-token" {
		t.Errorf("APIToken = %q, want %q", cfg.APIToken, "test-token")
	}
	if cfg.ZoneID != "test-zone" {
		t.Errorf("ZoneID = %q, want %q", cfg.ZoneID, "test-zone")
	}
	if len(cfg.RecordNames) != 1 || cfg.RecordNames[0] != "home.example.com" {
		t.Errorf("RecordNames = %v, want [home.example.com]", cfg.RecordNames)
	}
	if cfg.RecordType != "A" {
		t.Errorf("RecordType = %q, want %q", cfg.RecordType, "A")
	}
	if cfg.IPProvider != "https://api64.ipify.org" {
		t.Errorf("IPProvider = %q, want %q", cfg.IPProvider, "https://api64.ipify.org")
	}
	if cfg.Interval != 30*time.Minute {
		t.Errorf("Interval = %v, want %v", cfg.Interval, 30*time.Minute)
	}
}

func TestLoadCustomValues(t *testing.T) {
	clearEnv(t)
	setTestEnv(t, map[string]string{
		"CLOUDFLARE_API_TOKEN": "custom-token",
		"ZONE_ID":              "custom-zone",
		"RECORD_NAMES":         "nas.example.com,web.example.com",
		"RECORD_TYPE":          "A,AAAA",
		"INTERVAL":             "5m",
		"IP_PROVIDER":          "https://custom.provider/ip",
	})

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Interval != 5*time.Minute {
		t.Errorf("Interval = %v, want 5m", cfg.Interval)
	}
	if len(cfg.RecordNames) != 2 {
		t.Fatalf("RecordNames length = %d, want 2", len(cfg.RecordNames))
	}
	if cfg.RecordNames[0] != "nas.example.com" {
		t.Errorf("RecordNames[0] = %q, want %q", cfg.RecordNames[0], "nas.example.com")
	}
	if cfg.RecordNames[1] != "web.example.com" {
		t.Errorf("RecordNames[1] = %q, want %q", cfg.RecordNames[1], "web.example.com")
	}
	if cfg.RecordType != "A,AAAA" {
		t.Errorf("RecordType = %q, want %q", cfg.RecordType, "A,AAAA")
	}
	if cfg.IPProvider != "https://custom.provider/ip" {
		t.Errorf("IPProvider = %q, want %q", cfg.IPProvider, "https://custom.provider/ip")
	}
}

func TestLoadExpandedRecordTypes(t *testing.T) {
	clearEnv(t)
	setTestEnv(t, map[string]string{
		"CLOUDFLARE_API_TOKEN": "test-token",
		"ZONE_ID":              "test-zone",
		"RECORD_NAMES":         "home.example.com",
		"RECORD_TYPE":          "A,AAAA",
	})

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	types := cfg.ExpandedRecordTypes()
	if len(types) != 2 || types[0] != "A" || types[1] != "AAAA" {
		t.Errorf("ExpandedRecordTypes = %v, want [A AAAA]", types)
	}
}

func TestLoadMissingAPIToken(t *testing.T) {
	clearEnv(t)
	setTestEnv(t, map[string]string{
		"ZONE_ID":      "test-zone",
		"RECORD_NAMES": "home.example.com",
	})

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for missing API token, got nil")
	}
}

func TestLoadMissingZoneID(t *testing.T) {
	clearEnv(t)
	setTestEnv(t, map[string]string{
		"CLOUDFLARE_API_TOKEN": "test-token",
		"RECORD_NAMES":         "home.example.com",
	})

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for missing zone ID, got nil")
	}
}

func TestLoadMissingRecordNames(t *testing.T) {
	clearEnv(t)
	setTestEnv(t, map[string]string{
		"CLOUDFLARE_API_TOKEN": "test-token",
		"ZONE_ID":              "test-zone",
	})

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for missing record names, got nil")
	}
}

func TestLoadEmptyRecordNames(t *testing.T) {
	clearEnv(t)
	setTestEnv(t, map[string]string{
		"CLOUDFLARE_API_TOKEN": "test-token",
		"ZONE_ID":              "test-zone",
		"RECORD_NAMES":         " , , ",
	})

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for empty record names, got nil")
	}
}

func TestLoadInvalidInterval(t *testing.T) {
	clearEnv(t)
	setTestEnv(t, map[string]string{
		"CLOUDFLARE_API_TOKEN": "test-token",
		"ZONE_ID":              "test-zone",
		"RECORD_NAMES":         "home.example.com",
		"INTERVAL":             "not-a-duration",
	})

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for invalid interval, got nil")
	}
}

func TestLoadNegativeInterval(t *testing.T) {
	clearEnv(t)
	setTestEnv(t, map[string]string{
		"CLOUDFLARE_API_TOKEN": "test-token",
		"ZONE_ID":              "test-zone",
		"RECORD_NAMES":         "home.example.com",
		"INTERVAL":             "-5m",
	})

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for negative interval, got nil")
	}
}

func TestLoadInvalidRecordType(t *testing.T) {
	clearEnv(t)
	setTestEnv(t, map[string]string{
		"CLOUDFLARE_API_TOKEN": "test-token",
		"ZONE_ID":              "test-zone",
		"RECORD_NAMES":         "home.example.com",
		"RECORD_TYPE":          "MX",
	})

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for invalid record type, got nil")
	}
}
