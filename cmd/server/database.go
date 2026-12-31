package main

import (
	"context"
	"database/sql"
	"log/slog"
	"os"

	"app.recompile.muninn/internal/db"
	"app.recompile.muninn/sql/migrations"
	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
)

func (s *Server) connectDatabase() *sql.DB {
	// Connect to Database
	conn, err := sql.Open("sqlite", s.config.Server.DataDir+"/muninn.db?_foreign_keys=on&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		slog.Error("Failed to connect to database", "Error", err)
		os.Exit(1)
	}

	// Run Migrations
	provider, err := goose.NewProvider(goose.DialectSQLite3, conn, migrations.Files)
	if err != nil {
		slog.Error("Failed to create database migration provider", "Error", err)
		os.Exit(1)
	}

	results, err := provider.Up(context.Background())
	if err != nil {
		slog.Error("Failed to run database migrations", "Error", err)
		os.Exit(1)
	}

	for _, value := range results {
		slog.Info(value.String())
	}

	s.queries = *db.New(conn)
	return conn
}
