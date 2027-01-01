package auth

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"app.recompile.muninn/internal/db"
	"app.recompile.muninn/internal/utils"
)

type authContextKey string

const userContextKey authContextKey = "mn_user_context_key"

func (a Service) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, session, err := a.getUserAndSession(r)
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

func (a Service) AdminOnlyMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := GetUserFromContext(r)
		if err != nil {
			slog.Error("AuthMiddleware not set before AdminOnlyMiddleware", "endpoint", r.URL.Path)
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

func (a Service) getUserSession(r *http.Request) (db.UserSession, error) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return db.UserSession{}, err
	}

	hash := utils.HashToken(cookie.Value)
	session, err := a.queries.SessionWithToken(r.Context(), hash)
	if err != nil {
		return db.UserSession{}, err
	}

	return session, nil
}

func (a Service) getUserAndSession(r *http.Request) (db.User, db.UserSession, error) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return db.User{}, db.UserSession{}, err
	}

	hash := utils.HashToken(cookie.Value)
	userAndSession, err := a.queries.UserAndSessionFromToken(r.Context(), hash)
	if err != nil {
		return db.User{}, db.UserSession{}, err
	}

	return userAndSession.User, userAndSession.UserSession, nil
}

func GetUserFromContext(r *http.Request) (db.User, error) {
	rawUser := r.Context().Value(userContextKey)
	user, isValid := rawUser.(db.User)

	if !isValid {
		return db.User{}, ErrInvalidUser
	}

	return user, nil
}
