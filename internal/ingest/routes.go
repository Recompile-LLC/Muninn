package ingest

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"app.recompile.muninn/internal/db"
	"app.recompile.muninn/internal/token"
	"github.com/go-chi/chi/v5"
)

func (h Handler) RegisterRoutes(r chi.Router) {
	r.Post("/api/notify", h.handleNotify)
}

type notifyRequest struct {
	Title       string `json:"title"`
	Body        string `json:"body"`
	Link        string `json:"link"`
	RawPriority string `json:"priority"`
	priority    int
	Group       string `json:"group"`
}

func (h Handler) handleNotify(w http.ResponseWriter, r *http.Request) {
	// Read Bearer Auth
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		http.Error(w, "Invalid or missing Authorization header, expected Bearer token", http.StatusUnauthorized)
		return
	}

	authToken := strings.TrimPrefix(authHeader, "Bearer ")
	tokenHash := token.Hash(authToken)

	source, err := h.Queries.SourceByTokenHash(r.Context(), tokenHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "", http.StatusUnauthorized)
			return
		}

		slog.Error("Error finding source", "Error", err)
		http.Error(w, "Error finding Source", http.StatusInternalServerError)
		return
	}

	var nr notifyRequest
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	err = json.NewDecoder(r.Body).Decode(&nr)
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			http.Error(w, tooBig.Error(), http.StatusRequestEntityTooLarge)
			return
		}

		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	nr, err = h.normalizeRequest(nr, source.Name)
	if err != nil {
		slog.Error("Failed to normalize new message", "Error", err)
		http.Error(w, "failed to normalize message", http.StatusBadRequest)
		return
	}

	message, err := h.createMessage(r.Context(), nr, source)
	if err != nil {
		slog.Error("Failed to create a new message in the database", "Error", err)
		http.Error(w, "failed to create new message", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	fmt.Fprintln(w, message.ID)
}

func (h Handler) normalizeRequest(r notifyRequest, sourceName string) (notifyRequest, error) {
	r.Title = strings.TrimSpace(r.Title)
	runes := []rune(r.Title)
	if r.Title == "" {
		return notifyRequest{}, errMissingTitle
	} else if len(runes) > 255 {
		r.Title = string(runes[:255])
	}

	r.Body = strings.TrimSpace(r.Body)
	runes = []rune(r.Body)
	if len(runes) > h.Config.BodyLength {
		r.Body = string(runes[:h.Config.BodyLength])
	}

	r.Link = strings.TrimSpace(r.Link)
	if r.Link != "" {
		// Validate Link
		u, err := url.Parse(r.Link)
		if err != nil {
			slog.Warn("Invalid link provided for notification", "Error", err, "Link", r.Link)
			r.Link = ""
		} else if u.Scheme != "http" && u.Scheme != "https" {
			slog.Warn("None http link provided for notification", "Link", r.Link)
			r.Link = ""
		}
	}

	r.RawPriority = strings.TrimSpace(strings.ToLower(r.RawPriority))
	switch r.RawPriority {
	case "low":
		r.priority = 1
	case "normal":
		r.priority = 2
	case "high":
		r.priority = 3
	case "urgent":
		r.priority = 4
	default:
		r.priority = 2
	}

	r.Group = strings.TrimSpace(r.Group)
	runes = []rune(r.Group)
	if r.Group == "" {
		r.Group = sourceName
	} else if len(runes) > 255 {
		slog.Warn("Group name exceeded 255 characters for notification", "Group", r.Group)
		r.Group = sourceName
	}

	return r, nil
}

func (h Handler) createMessage(ctx context.Context, r notifyRequest, s db.Source) (db.Message, error) {
	tx, err := h.DB.Begin()
	if err != nil {
		return db.Message{}, err
	}

	q := h.Queries.WithTx(tx)
	defer tx.Rollback()

	message, err := q.CreateMessage(ctx, db.CreateMessageParams{
		SourceID: sql.NullString{String: s.ID, Valid: true},
		Title:    r.Title,
		Body:     r.Body,
		Link:     r.Link,
		Priority: int64(r.priority),
		GroupKey: r.Group,
	})
	if err != nil {
		return db.Message{}, err
	}

	err = q.AddToAllInboxes(ctx, message.ID)
	if err != nil {
		return db.Message{}, err
	}

	err = tx.Commit()
	if err != nil {
		return db.Message{}, err
	}

	return message, nil
}
