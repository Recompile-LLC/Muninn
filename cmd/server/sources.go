package main

import "app.recompile.muninn/internal/sources"

func (s *Server) setupSources() {
	s.sources = sources.Handler{
		Queries:      s.queries,
		RequireUser:  s.auth.RequireUser,
		RequireAdmin: s.auth.RequireAdmin,
	}
}
