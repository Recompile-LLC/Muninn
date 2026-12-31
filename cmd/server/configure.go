package main

import (
	"log/slog"
	"os"

	"app.recompile.muninn/internal/config"
	"app.recompile.muninn/internal/wp"
)

func (s *Server) setupConfig() {
	// Load Config
	conf, err := config.LoadConfig()
	if err != nil {
		slog.Error("Failed to load config", "Error", err)
		os.Exit(1)
	}

	// Create Data Dir if Missing
	err = os.MkdirAll(conf.Server.DataDir, 0700)
	if err != nil {
		slog.Error("Failed to load config", "Error", err)
		os.Exit(1)
	}

	// Update VAPID Config
	wpConfig, err := wp.NewConfig(conf.WebPush)
	if err != nil {
		slog.Error("Failed to load VAPID config", "Error", err)
		os.Exit(1)
	}

	conf.WebPush = wpConfig

	s.config = conf
}
