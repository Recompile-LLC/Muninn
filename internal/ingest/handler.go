package ingest

import (
	"database/sql"

	"app.recompile.muninn/internal/config"
	"app.recompile.muninn/internal/db"
)

type Handler struct {
	DB      *sql.DB
	Queries db.Queries
	Config  config.Notifications
}
