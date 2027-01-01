package main

import (
	"app.recompile.muninn/internal/wp"
)

func (s *Server) setupNotifiers() {
	s.web = wp.WebPush{
		Config: s.config.WebPush,
	}

	// TODO: Remove Once Notifiers Are Setup Properly
	s.notifier = wp.Notifier{
		Options: s.web.Options(),
	}
}
