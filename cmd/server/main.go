package main

import (
	"database/sql"

	"app.recompile.muninn/internal/auth"
	"app.recompile.muninn/internal/config"
	"app.recompile.muninn/internal/db"
	"app.recompile.muninn/internal/ingest"
	"app.recompile.muninn/internal/notify"
	"app.recompile.muninn/internal/push"
	"app.recompile.muninn/internal/sources"
	"github.com/go-chi/chi/v5"
)

type Server struct {
	config   config.Config
	notifier notify.Notifier
	db       *sql.DB
	queries  db.Queries
	auth     auth.Service
	router   *chi.Mux
	push     push.Handler
	sources  sources.Handler
	ingest   ingest.Handler
}

func main() {
	// Start Creating Server
	server := Server{
		router: chi.NewRouter(),
	}

	server.setupConfig()
	server.connectDatabase()
	defer server.db.Close()
	server.setupAuth()
	server.setupSources()
	server.setupIngest()
	server.setupPush()
	server.serve()
}
