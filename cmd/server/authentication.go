package main

import (
	"log/slog"
	"os"

	"app.recompile.muninn/internal/auth"
)

func (s *Server) setupAuthentication() {
	a, err := auth.NewAuthentication(s.queries, s.config)
	if err != nil {
		slog.Error("Failed to setup authentication configuration", "Error", err)
		os.Exit(1)
	}

	s.auth = a
	s.auth.RegisterAuthHandlers(s.mux)
}
