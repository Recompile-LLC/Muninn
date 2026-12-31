package auth

import (
	"log/slog"
	"net/http"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const (
	stateCookie    = "mn_oidc_state"
	nonceCookie    = "mn_oidc_nonce"
	verifierCookie = "mn_oidc_verifier"
)

func (a Authentication) RegisterAuthHandlers(mux *http.ServeMux) {
	mux.HandleFunc("GET /auth/login", a.handleLogin)
	mux.HandleFunc("GET /auth/callback", a.handleCallback)
}

func (a Authentication) handleLogin(w http.ResponseWriter, r *http.Request) {
	state := oauth2.GenerateVerifier()
	nonce := oauth2.GenerateVerifier()
	verifier := oauth2.GenerateVerifier()

	a.setLoginCookie(w, stateCookie, state)
	a.setLoginCookie(w, nonceCookie, nonce)
	a.setLoginCookie(w, verifierCookie, verifier)

	url := a.oauthConfig.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier))
	http.Redirect(w, r, url, http.StatusFound)
}

func (a Authentication) handleCallback(w http.ResponseWriter, r *http.Request) {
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
		slog.Error("OIDC code exchange failed", "error", err)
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
		slog.Error("OIDC ID token rejected", "error", err)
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
		slog.Error("OIDC claims could not be read", "error", err)
		http.Error(w, "Login failed", http.StatusUnauthorized)
		return
	}

	// clear login cookies
	a.clearLoginCookie(w, stateCookie)
	a.clearLoginCookie(w, nonceCookie)
	a.clearLoginCookie(w, verifierCookie)

	// TODO: find or create the user, start a session, then redirect to "/".
	slog.Info("Logged in", "subject", idToken.Subject, "name", claims.Name, "groups", claims.Groups)
	w.Write([]byte("Hello " + claims.Name))
}

func (a Authentication) setLoginCookie(w http.ResponseWriter, name string, value string) {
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

func (a Authentication) clearLoginCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{
		Name:   name,
		Path:   "/auth",
		MaxAge: -1,
	})
}
