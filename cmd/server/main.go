package main

import (
	"database/sql"

	"app.recompile.muninn/internal/auth"
	"app.recompile.muninn/internal/config"
	"app.recompile.muninn/internal/db"
	"app.recompile.muninn/internal/notify"
	"app.recompile.muninn/internal/wp"
	"github.com/go-chi/chi/v5"
)

type Server struct {
	config   config.Config
	notifier notify.Notifier
	db       *sql.DB
	queries  db.Queries
	auth     auth.Authentication
	router   *chi.Mux
	web      wp.WebPush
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
	server.setupNotifiers()
	server.startHTTPService()
}
