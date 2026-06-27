// cloudflareddns is a containerised Dynamic DNS updater that periodically
// checks the public IP address and updates Cloudflare DNS A/AAAA records
// when the IP changes. All configuration is supplied via environment variables.
package main

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cloudflareddns/internal/cloudflare"
	"cloudflareddns/internal/config"
	"cloudflareddns/internal/provider"
)

func main() {
	// Structured JSON logger writing to stderr.
	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	// Load configuration from environment variables.
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	slog.Info("configuration loaded",
		"zone_id", cfg.ZoneID,
		"record_names", cfg.RecordNames,
		"record_type", cfg.RecordType,
		"interval", cfg.Interval.String(),
		"ip_provider", cfg.IPProvider,
	)

	// Set up signal handling for graceful shutdown.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Channel used to wake the sleep when a shutdown signal arrives.
	done := make(chan struct{})

	// Run the signal handler in a background goroutine.
	go func() {
		sig := <-sigCh
		slog.Info("received signal, shutting down gracefully", "signal", sig.String())
		close(done)
	}()

	// Main update loop.
	for {
		select {
		case <-done:
			slog.Info("shutdown complete")
			return
		default:
		}

		slog.Info("starting iteration")
		runIteration(cfg)

		slog.Info("iteration complete, sleeping", "interval", cfg.Interval.String())

		// Sleep for the configured interval, but wake early if a signal arrives.
		select {
		case <-done:
			slog.Info("shutdown during sleep")
			return
		case <-time.After(cfg.Interval):
			// continue to next iteration
		}
	}
}

// runIteration performs a single DDNS update cycle: fetch the public IP, then
// synchronise each configured DNS record with Cloudflare.
func runIteration(cfg *config.Config) {
	// 1. Fetch the current public IP.
	publicIP, err := provider.GetPublicIP(cfg.IPProvider)
	if err != nil {
		slog.Error("failed to fetch public IP", "error", err)
		return
	}
	slog.Info("fetched public IP", "ip", publicIP)

	// 2. For each record name and type, compare and update.
	recordTypes := cfg.ExpandedRecordTypes()

	for _, recordName := range cfg.RecordNames {
		for _, recordType := range recordTypes {
			syncRecord(cfg, recordName, recordType, publicIP)
		}
	}
}

// syncRecord ensures a single DNS record matches the given public IP. It
// queries the current value from Cloudflare, then creates or updates the
// record as needed.
func syncRecord(cfg *config.Config, recordName, recordType, publicIP string) {
	logger := slog.With("record", recordName, "type", recordType)

	// Get the current record value from Cloudflare.
	currentIP, recordID, err := cloudflare.GetCurrentRecordIP(
		cfg.APIToken, cfg.ZoneID, recordName, recordType,
	)
	if err != nil {
		logger.Error("failed to query current DNS record", "error", err)
		return
	}

	// If the IP matches, nothing to do.
	if currentIP == publicIP {
		logger.Info("no update needed", "ip", publicIP)
		return
	}

	// If the record exists but IP differs, update it.
	if recordID != "" {
		logger.Info("updating DNS record", "old_ip", currentIP, "new_ip", publicIP)
		if err := cloudflare.UpdateRecord(
			cfg.APIToken, cfg.ZoneID, recordID, recordName, recordType, publicIP,
		); err != nil {
			logger.Error("failed to update DNS record", "error", err)
		}
		return
	}

	// Record does not exist — create it.
	logger.Info("creating new DNS record", "ip", publicIP)
	if err := cloudflare.CreateRecord(
		cfg.APIToken, cfg.ZoneID, recordName, recordType, publicIP,
	); err != nil {
		logger.Error("failed to create DNS record", "error", err)
	}
}
