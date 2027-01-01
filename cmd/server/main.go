package main

import (
	"database/sql"

	"app.recompile.muninn/internal/auth"
	"app.recompile.muninn/internal/config"
	"app.recompile.muninn/internal/db"
	"app.recompile.muninn/internal/notify"
	"app.recompile.muninn/internal/sources"
	"app.recompile.muninn/internal/wp"
	"github.com/go-chi/chi/v5"
)

type Server struct {
	config   config.Config
	notifier notify.Notifier
	db       *sql.DB
	queries  db.Queries
	auth     auth.Service
	router   *chi.Mux
	web      wp.WebPush
	sources  sources.Handler
}

func main() {
	// Start Creating Server
	server := Server{
		router: chi.NewRouter(),
	}

	server.setupConfig()
	server.connectDatabase()
	defer server.db.Close()
	server.setupAuthentication()
	server.setupSources()
	server.setupNotifiers()
	server.startHTTPService()
}
