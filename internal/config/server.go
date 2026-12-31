package config

type Server struct {
	Port      int
	PublicURL string
	DataDir   string
}

func loadServer(l *loader) Server {
	return Server{
		Port:      l.loadIntOrDefault("MN_PORT", 8080),
		PublicURL: l.loadRequired("MN_PUBLIC_URL"),
		DataDir:   l.loadOrDefault("MN_DATA_DIR", "/data"),
	}
}
