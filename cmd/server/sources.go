package main

import "app.recompile.muninn/internal/sources"

func (s *Server) setupSources() {
	s.sources = sources.Sources{
		Queries:             s.queries,
		AuthMiddleware:      s.auth.AuthMiddleware,
		AdminOnlyMiddleware: s.auth.AdminOnlyMiddleware,
	}
}
