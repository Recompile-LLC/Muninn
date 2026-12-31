package main

import (
	"net/http"

	"app.recompile.muninn/internal/auth"
	"app.recompile.muninn/internal/config"
	"app.recompile.muninn/internal/db"
	"app.recompile.muninn/internal/notify"
)

type Server struct {
	config   config.Config
	notifier notify.Notifier
	queries  db.Queries
	auth     auth.Authentication
	mux      *http.ServeMux
}

func main() {
	// Start Creating Server
	server := Server{
		mux: http.NewServeMux(),
	}

	server.setupConfig()
	dbConn := server.connectDatabase()
	defer dbConn.Close()
	server.setupAuthentication()
	server.setupNotifiers()
	server.startHTTPService()
}
