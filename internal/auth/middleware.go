package auth

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"app.recompile.muninn/internal/db"
	"app.recompile.muninn/internal/token"
)

type contextKey string

const userContextKey contextKey = "mn_user_context_key"

func (s Service) RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, session, err := s.userAndSessionFromRequest(r)
		if err != nil {
			slog.Info("Unauthorized client attempted to access resource")
			http.Redirect(w, r, "/auth/login", http.StatusFound)
			return
		}

		if session.Expiry.Before(time.Now()) {
			http.Redirect(w, r, "/auth/login", http.StatusFound)
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey, user)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s Service) RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := UserFromContext(r)
		if err != nil {
			slog.Error("RequireUser not set before RequireAdmin", "endpoint", r.URL.Path)
			http.Error(w, "You shouldn't be here...", http.StatusInternalServerError)
			return
		}

		if !user.IsAdmin {
			slog.Warn("Non authorized user attempted to access an admin only endpoint", "user", user.DisplayName)
			http.Error(w, "This user is not authorized to access this endpoint", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (s Service) sessionFromRequest(r *http.Request) (db.UserSession, error) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return db.UserSession{}, err
	}

	hash := token.Hash(cookie.Value)
	session, err := s.queries.SessionByTokenHash(r.Context(), hash)
	if err != nil {
		return db.UserSession{}, err
	}

	return session, nil
}

func (s Service) userAndSessionFromRequest(r *http.Request) (db.User, db.UserSession, error) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return db.User{}, db.UserSession{}, err
	}

	hash := token.Hash(cookie.Value)
	userAndSession, err := s.queries.UserAndSessionByTokenHash(r.Context(), hash)
	if err != nil {
		return db.User{}, db.UserSession{}, err
	}

	return userAndSession.User, userAndSession.UserSession, nil
}

func UserFromContext(r *http.Request) (db.User, error) {
	rawUser := r.Context().Value(userContextKey)
	user, isValid := rawUser.(db.User)

	if !isValid {
		return db.User{}, ErrNoUser
	}

	return user, nil
}
