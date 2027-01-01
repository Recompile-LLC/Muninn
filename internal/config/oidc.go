package config

type OIDC struct {
	IssuerURL    string
	ClientID     string
	ClientSecret string
	SessionTTL   int
}

func loadOIDC(l *loader) OIDC {
	return OIDC{
		IssuerURL:    l.loadRequired("MN_OIDC_ISSUER_URL"),
		ClientID:     l.loadRequired("MN_OIDC_CLIENT_ID"),
		ClientSecret: l.loadRequired("MN_OIDC_CLIENT_SECRET"),
		SessionTTL:   l.loadIntOrDefault("MN_SESSION_TTL", 3600),
	}
}
