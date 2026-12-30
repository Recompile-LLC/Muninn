package main

import (
	"log/slog"
	"os"

	"app.recompile.muninn/internal/db"
	"app.recompile.muninn/internal/notify"
	"app.recompile.muninn/internal/wp"
)

type Server struct {
	notifier notify.Notifier
	queries  db.Queries
}

func main() {
	opt, err := wp.LoadPWAOptions()
	if err != nil {
		slog.Error("Failed to load Required WebPush Information", "Error", err)
		os.Exit(1)
	}

	queries, conn, err := connectToDatabase()
	if err != nil {
		slog.Error("Failed to open connection to Database", "Error", err)
		os.Exit(1)
	}

	defer conn.Close()

	server := Server{
		notifier: wp.Notifier{
			Options: *opt,
		},
		queries: queries,
	}

	server.startHTTPService()
}
