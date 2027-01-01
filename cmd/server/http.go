package main

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (s *Server) serve() {
	files := http.FileServer(http.Dir("./web"))

	cop := http.NewCrossOriginProtection()
	s.router.Use(cop.Handler)

	// Public
	s.auth.RegisterRoutes(s.router)
	s.router.Handle("/*", files)

	// Package Managed
	s.sources.RegisterRoutes(s.router)
	s.ingest.RegisterRoutes(s.router)

	// Protected
	s.router.Group(func(r chi.Router) {
		r.Use(s.auth.RequireUser)
		r.Get("/", files.ServeHTTP)
		s.push.RegisterRoutes(r)
	})

	port := strconv.Itoa(s.config.Server.Port)
	slog.Info("Starting service on port " + port)
	slog.Error(http.ListenAndServe(":"+port, s.router).Error())
}
