package config

type Config struct {
	OIDC   OIDC
	Server Server
	Push   Push
}

func LoadConfig() (Config, error) {
	var l loader

	oidc := loadOIDC(&l)
	server := loadServer(&l)
	push := loadPush(&l, server.DataDir)

	err := l.err()
	if err != nil {
		return Config{}, err
	}

	return Config{
		OIDC:   oidc,
		Server: server,
		Push:   push,
	}, nil
}
