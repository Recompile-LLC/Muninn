package main

import "app.recompile.muninn/internal/ingest"

func (s *Server) setupIngest() {
	s.ingest = ingest.Handler{
		DB:      s.db,
		Queries: s.queries,
		Config:  s.config.Notifications,
	}
}
