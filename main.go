package main

import (
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/BurntSushi/toml"
)

func main() {
	var configPath string
	flag.StringVar(&configPath, "config", "config.toml", "Path to configuration file")
	flag.Parse()

	// Setup logger with debug level for troubleshooting
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	// Load configuration
	var config Config
	if _, err := toml.DecodeFile(configPath, &config); err != nil {
		logger.Error("Failed to load configuration", "error", err.Error())
		os.Exit(1)
	}

	// Validate configuration
	if err := config.Validate(); err != nil {
		logger.Error("Configuration validation failed", "error", err.Error())
		os.Exit(1)
	}

	logger.Info("Configuration loaded", "jobs", len(config.Jobs))

	// Create HTTP client
	client := NewHTTPClient(config.OAuth2, logger)

	// Create and start scheduler
	scheduler := NewScheduler(config.Jobs, client, logger)
	scheduler.Start()

	// Wait for shutdown signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	logger.Info("Scheduler started, waiting for shutdown signal")
	<-sigChan

	logger.Info("Shutdown signal received")
	scheduler.Stop()
	logger.Info("Scheduler stopped")
}
