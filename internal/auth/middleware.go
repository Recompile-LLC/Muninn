package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"net/http"
	"time"
)

func (a Authentication) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookie)
		if err != nil {
			// Should always be ErrNoCookie
			slog.Info("Unauthorized client attempted to access resource")
			http.Redirect(w, r, "/auth/login", http.StatusFound)
			return
		}

		tokenHash := sha256.Sum256([]byte(cookie.Value))
		session, err := a.queries.SessionWithToken(r.Context(), hex.EncodeToString(tokenHash[:]))
		if err != nil {
			slog.Warn("Unknown or Expired token used attemping to access resource")
			http.Redirect(w, r, "/auth/login", http.StatusFound)
			return
		}

		if session.Expiry.Before(time.Now()) {
			http.Redirect(w, r, "/auth/login", http.StatusFound)
			return
		}

		next.ServeHTTP(w, r)
	})
}
