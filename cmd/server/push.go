package main

import (
	"app.recompile.muninn/internal/push"
)

func (s *Server) setupPush() {
	s.push = push.Handler{
		Config: s.config.Push,
	}

	// TODO: Remove Once Notifiers Are Setup Properly
	s.notifier = push.Notifier{
		Options: s.push.Options(),
	}
}
