package main

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"app.recompile.muninn/internal/notify"
	"github.com/go-chi/chi/v5"
)

func (s *Server) startHTTPService() {
	files := http.FileServer(http.Dir("./web"))

	cop := http.NewCrossOriginProtection()
	s.router.Use(cop.Handler)

	// Public
	s.auth.RegisterAuthHandlers(s.router)
	s.router.Handle("/*", files)
	s.router.Post("/api/notify", s.handleNotify)

	s.sources.RegisterSourceHandlers(s.router)

	// Protected
	s.router.Group(func(r chi.Router) {
		r.Use(s.auth.AuthMiddleware)
		r.Get("/", files.ServeHTTP)
		s.web.RegisterWPHandlers(r)
	})

	port := strconv.Itoa(s.config.Server.Port)
	slog.Info("Starting service on port " + port)
	slog.Error(http.ListenAndServe(":"+port, s.router).Error())
}

func (s *Server) handleNotify(w http.ResponseWriter, r *http.Request) {
	n := notify.Notification{}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	n = notify.Notification{
		Title:   r.FormValue("title"),
		Message: r.FormValue("message"),
		Delay:   5,
	}

	time.Sleep(time.Duration(n.Delay) * time.Second)

	err := s.notifier.Send(n)
	if err != nil {
		slog.Error("Error sending message: ", "error", err.Error())
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
}
