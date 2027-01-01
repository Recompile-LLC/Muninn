package auth

import (
	"log/slog"
	"net/http"
	"time"

	"app.recompile.muninn/internal/db"
	"app.recompile.muninn/internal/utils"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-chi/chi/v5"
	"golang.org/x/oauth2"
)

const (
	stateCookie    = "mn_oidc_state"
	nonceCookie    = "mn_oidc_nonce"
	verifierCookie = "mn_oidc_verifier"
	sessionCookie  = "mn_oidc_session"
)

func (a Service) RegisterAuthHandlers(router chi.Router) {
	router.Get("/auth/login", a.handleLogin)
	router.Get("/auth/callback", a.handleCallback)
	router.Post("/auth/logout", a.handleLogout)
}

func (a Service) handleLogin(w http.ResponseWriter, r *http.Request) {
	state := oauth2.GenerateVerifier()
	nonce := oauth2.GenerateVerifier()
	verifier := oauth2.GenerateVerifier()

	a.setLoginCookie(w, stateCookie, state)
	a.setLoginCookie(w, nonceCookie, nonce)
	a.setLoginCookie(w, verifierCookie, verifier)

	url := a.oauthConfig.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier))
	http.Redirect(w, r, url, http.StatusFound)
}

func (a Service) handleCallback(w http.ResponseWriter, r *http.Request) {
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
	token, err := a.oauthConfig.Exchange(ctx, r.URL.Query().Get("code"), oauth2.VerifierOption(verifier.Value))
	if err != nil {
		slog.Error("OIDC code exchange failed", "Error", err)
		http.Error(w, "Login failed", http.StatusUnauthorized)
		return
	}

	// Verify id token was provided for this login
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		slog.Error("OIDC response had no id_token")
		http.Error(w, "Login failed", http.StatusUnauthorized)
		return
	}
	idToken, err := a.provider.Verifier(&oidc.Config{ClientID: a.oidcConfig.ClientID}).Verify(ctx, rawIDToken)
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
	a.clearLoginCookie(w, stateCookie)
	a.clearLoginCookie(w, nonceCookie)
	a.clearLoginCookie(w, verifierCookie)

	// Add / Fetch user from database
	user, err := a.upsertUser(r.Context(), idToken.Issuer, idToken.Subject, claims.Email, claims.Name, claims.Groups)
	if err != nil {
		slog.Error("Failed to upsert user into database", "Error", err)
		http.Error(w, "Failed to login user", http.StatusInternalServerError)
		return
	}

	secure := utils.NewSecureToken()
	err = a.queries.CreateUserSession(r.Context(), db.CreateUserSessionParams{
		UserID:    user.ID,
		TokenHash: secure.Hash,
		Expiry:    time.Now().Add(time.Second * time.Duration(a.oidcConfig.AuthTTL)).UTC(),
	})
	if err != nil {
		slog.Error("Failed to create user session", "Error", err)
		http.Error(w, "Failed to login user", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    secure.Token,
		Path:     "/",
		MaxAge:   a.oidcConfig.AuthTTL,
		HttpOnly: true,
		Secure:   a.secureCookies,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, "/", http.StatusFound)
}

func (a Service) handleLogout(w http.ResponseWriter, r *http.Request) {
	session, err := a.getUserSession(r)
	if err != nil {
		http.Redirect(w, r, "/auth/login", http.StatusFound)
		return
	}

	err = a.queries.DeleteUserSession(r.Context(), session.TokenHash)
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

func (a Service) setLoginCookie(w http.ResponseWriter, name string, value string) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/auth",
		MaxAge:   600, // 10 Minutes
		HttpOnly: true,
		Secure:   a.secureCookies,
		SameSite: http.SameSiteLaxMode,
	})
}

func (a Service) clearLoginCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{
		Name:   name,
		Path:   "/auth",
		MaxAge: -1,
	})
}
