package config

type Config struct {
	OIDC    OIDC
	Server  Server
	WebPush WebPush
}

func LoadConfig() (Config, error) {
	var l loader

	oidc := loadOIDC(&l)
	server := loadServer(&l)
	webPush := loadWebPush(&l, server.DataDir)

	err := l.err()
	if err != nil {
		return Config{}, err
	}

	return Config{
		OIDC:    oidc,
		Server:  server,
		WebPush: webPush,
	}, nil
}
