package auth

import (
	"context"
	"database/sql"
	"strings"

	"app.recompile.muninn/internal/config"
	"app.recompile.muninn/internal/db"
	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

type Authentication struct {
	db            *sql.DB
	queries       db.Queries
	oidcConfig    config.OIDC
	secureCookies bool
	provider      *oidc.Provider
	oauthConfig   oauth2.Config
}

func NewAuthentication(sdb *sql.DB, queries db.Queries, conf config.Config) (Authentication, error) {
	provider, err := oidc.NewProvider(context.Background(), conf.OIDC.IssuerURL)
	if err != nil {
		return Authentication{}, err
	}

	return Authentication{
		db:            sdb,
		queries:       queries,
		oidcConfig:    conf.OIDC,
		secureCookies: strings.HasPrefix(conf.Server.PublicURL, "https://"),
		provider:      provider,
		oauthConfig: oauth2.Config{
			ClientID:     conf.OIDC.ClientID,
			ClientSecret: conf.OIDC.ClientSecret,
			Endpoint:     provider.Endpoint(),
			RedirectURL:  conf.Server.PublicURL + "/auth/callback",
			Scopes:       []string{"openid", "profile", "email", "groups"},
		},
	}, nil
}
