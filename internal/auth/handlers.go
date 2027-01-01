package auth

import (
	"log/slog"
	"net/http"
	"time"

	"app.recompile.muninn/internal/db"
	"app.recompile.muninn/internal/token"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-chi/chi/v5"
	"golang.org/x/oauth2"
)

const (
	stateCookie    = "mn_oidc_state"
	nonceCookie    = "mn_oidc_nonce"
	verifierCookie = "mn_oidc_verifier"
	sessionCookie  = "mn_session"
)

func (s Service) RegisterRoutes(router chi.Router) {
	router.Get("/auth/login", s.handleLogin)
	router.Get("/auth/callback", s.handleCallback)
	router.Post("/auth/logout", s.handleLogout)
}

func (s Service) handleLogin(w http.ResponseWriter, r *http.Request) {
	state := oauth2.GenerateVerifier()
	nonce := oauth2.GenerateVerifier()
	verifier := oauth2.GenerateVerifier()

	s.setLoginCookie(w, stateCookie, state)
	s.setLoginCookie(w, nonceCookie, nonce)
	s.setLoginCookie(w, verifierCookie, verifier)

	url := s.oauthConfig.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier))
	http.Redirect(w, r, url, http.StatusFound)
}

func (s Service) handleCallback(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Check for same browser
	state, err := r.Cookie(stateCookie)
	if err != nil || r.URL.Query().Get("state") != state.Value {
		http.Error(w, "Login expired, please try again", http.StatusBadRequest)
		return
	}
	nonce, err := r.Cookie(nonceCookie)
	if err != nil {
		http.Error(w, "Login expired, please try again", http.StatusBadRequest)
		return
	}
	verifier, err := r.Cookie(verifierCookie)
	if err != nil {
		http.Error(w, "Login expired, please try again", http.StatusBadRequest)
		return
	}

	// Swap code for tokens
	oauthToken, err := s.oauthConfig.Exchange(ctx, r.URL.Query().Get("code"), oauth2.VerifierOption(verifier.Value))
	if err != nil {
		slog.Error("OIDC code exchange failed", "Error", err)
		http.Error(w, "Login failed", http.StatusUnauthorized)
		return
	}

	// Verify id token was provided for this login
	rawIDToken, ok := oauthToken.Extra("id_token").(string)
	if !ok {
		slog.Error("OIDC response had no id_token")
		http.Error(w, "Login failed", http.StatusUnauthorized)
		return
	}
	idToken, err := s.provider.Verifier(&oidc.Config{ClientID: s.oidcConfig.ClientID}).Verify(ctx, rawIDToken)
	if err != nil || idToken.Nonce != nonce.Value {
		slog.Error("OIDC ID token rejected", "Error", err)
		http.Error(w, "Login failed", http.StatusUnauthorized)
		return
	}

	// Read login user information
	var claims struct {
		Email         string   `json:"email"`
		EmailVerified bool     `json:"email_verified"`
		Name          string   `json:"name"`
		Groups        []string `json:"groups"`
	}
	if err := idToken.Claims(&claims); err != nil {
		slog.Error("OIDC claims could not be read", "Error", err)
		http.Error(w, "Login failed", http.StatusUnauthorized)
		return
	}

	if claims.Email == "" {
		slog.Warn("User Authorized with no Email")
		http.Error(w, "Login failed - Accounts must include an email", http.StatusUnauthorized)
		return
	}

	// clear login cookies
	s.clearLoginCookie(w, stateCookie)
	s.clearLoginCookie(w, nonceCookie)
	s.clearLoginCookie(w, verifierCookie)

	// Add / Fetch user from database
	user, err := s.upsertUser(r.Context(), idToken.Issuer, idToken.Subject, claims.Email, claims.Name, claims.Groups)
	if err != nil {
		slog.Error("Failed to upsert user into database", "Error", err)
		http.Error(w, "Failed to login user", http.StatusInternalServerError)
		return
	}

	secure := token.New()
	err = s.queries.CreateSession(r.Context(), db.CreateSessionParams{
		UserID:    user.ID,
		TokenHash: secure.Hash,
		Expiry:    time.Now().Add(time.Second * time.Duration(s.oidcConfig.SessionTTL)).UTC(),
	})
	if err != nil {
		slog.Error("Failed to create user session", "Error", err)
		http.Error(w, "Failed to login user", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    secure.Value,
		Path:     "/",
		MaxAge:   s.oidcConfig.SessionTTL,
		HttpOnly: true,
		Secure:   s.secureCookies,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, "/", http.StatusFound)
}

func (s Service) handleLogout(w http.ResponseWriter, r *http.Request) {
	session, err := s.sessionFromRequest(r)
	if err != nil {
		http.Redirect(w, r, "/auth/login", http.StatusFound)
		return
	}

	err = s.queries.DeleteSession(r.Context(), session.TokenHash)
	if err != nil {
		slog.Error("Failed to delete user session from database", "error", err)
		http.Error(w, "Failed to logout user", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:   sessionCookie,
		Path:   "/",
		MaxAge: -1,
	})

	http.Redirect(w, r, "/auth/login", http.StatusFound)
}

func (s Service) setLoginCookie(w http.ResponseWriter, name string, value string) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/auth",
		MaxAge:   600, // 10 Minutes
		HttpOnly: true,
		Secure:   s.secureCookies,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s Service) clearLoginCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{
		Name:   name,
		Path:   "/auth",
		MaxAge: -1,
	})
}
