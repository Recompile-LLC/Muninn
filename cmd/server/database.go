package main

import (
	"context"
	"database/sql"
	"log/slog"
	"os"

	"app.recompile.muninn/internal/db"
	"app.recompile.muninn/internal/utils"
	"app.recompile.muninn/sql/migrations"
	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
)

func connectToDatabase() (db.Queries, *sql.DB, error) {
	dataDir, err := utils.LoadEnvironmentValueOrDefault("MN_DATA_DIR", "/data")
	if err != nil {
		return db.Queries{}, nil, err
	}

	// Create the directory if it doesn' exist
	err = os.MkdirAll(dataDir, 0700)
	if err != nil {
		return db.Queries{}, nil, err
	}

	// Connect to the Database, creating it if needed.
	conn, err := sql.Open("sqlite", dataDir+"/muninn.db?_foreign_keys=on&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return db.Queries{}, nil, err
	}

	// Run Migrations
	provider, err := goose.NewProvider(goose.DialectSQLite3, conn, migrations.Files)
	if err != nil {
		return db.Queries{}, nil, err
	}

	results, err := provider.Up(context.Background())
	if err != nil {
		return db.Queries{}, nil, err
	}

	for _, value := range results {
		slog.Info(value.String())
	}

	return *db.New(conn), conn, nil
}
