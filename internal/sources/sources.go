package sources

import (
	"net/http"

	"app.recompile.muninn/internal/db"
)

type Sources struct {
	Queries db.Queries

	// Auth Middleware
	AuthMiddleware      func(http.Handler) http.Handler
	AdminOnlyMiddleware func(http.Handler) http.Handler
}
