package sources

import (
	"net/http"

	"app.recompile.muninn/internal/db"
)

type Handler struct {
	Queries db.Queries

	// Auth Middleware
	RequireUser  func(http.Handler) http.Handler
	RequireAdmin func(http.Handler) http.Handler
}
