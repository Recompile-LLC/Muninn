package main

import (
	"app.recompile.muninn/internal/config"
	"app.recompile.muninn/internal/db"
	"app.recompile.muninn/internal/notify"
)

type Server struct {
	config   config.Config
	notifier notify.Notifier
	queries  db.Queries
}

func main() {
	// Start Creating Server
	var server Server

	server.setupConfig()
	dbConn := server.connectDatabase()
	defer dbConn.Close()

	server.startHTTPService()
}
