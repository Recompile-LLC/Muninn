package sources

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strings"

	"app.recompile.muninn/internal/db"
	"app.recompile.muninn/internal/token"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

var validID = regexp.MustCompile("^[A-Za-z0-9_~-]{1,64}$")

func (h Handler) RegisterRoutes(router chi.Router) {
	router.Group(func(r chi.Router) {
		r.Use(h.RequireUser)

		r.Use(h.RequireAdmin)
		r.Post("/api/sources", h.handleCreate)
	})
}

func (h Handler) handleCreate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		http.Error(w, "Missing required value: 'name'", http.StatusBadRequest)
		return
	}

	id := strings.TrimSpace(r.FormValue("id"))
	if id == "" {
		id = uuid.New().String()
	} else {
		// Validate ID
		if !validID.MatchString(id) {
			http.Error(w, "Invalid ID: id must be URL safe and between 1-64 characters", http.StatusBadRequest)
			return
		}
	}

	secure := token.New()
	source, err := h.Queries.CreateSource(r.Context(), db.CreateSourceParams{
		ID:        id,
		Name:      name,
		TokenHash: secure.Hash,
	})

	if err != nil {
		var sqliteError *sqlite.Error
		if errors.As(err, &sqliteError) {
			switch sqliteError.Code() {
			case sqlite3.SQLITE_CONSTRAINT_UNIQUE:
				http.Error(w, "Failed to create new source, source with that name already exists", http.StatusConflict)
				return
			case sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY:
				http.Error(w, "Failed to create new source, source with that id already exists", http.StatusConflict)
				return
			}
		}

		slog.Error("Failed to create source in database", "error", err)
		http.Error(w, "Failed to create new source", http.StatusInternalServerError)
		return
	}

	response := createResponse{
		ID:     source.ID,
		Secret: secure.Value,
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		slog.Error("Failed to encode json value", "error", err)
		http.Error(w, "Failed to create new source", http.StatusInternalServerError)
	}
}

type createResponse struct {
	ID     string `json:"id"`
	Secret string `json:"secret"`
}
