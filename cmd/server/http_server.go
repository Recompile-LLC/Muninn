package main

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"app.recompile.muninn/internal/notify"
)

func (s *Server) startHTTPService() {
	port := strconv.Itoa(s.config.Server.Port)
	slog.Info("Starting service on port " + port)

	s.mux.Handle("/", http.FileServer(http.Dir("./web")))
	s.mux.HandleFunc("POST /notify", s.handleNotify)

	slog.Info(http.ListenAndServe(":"+port, s.mux).Error())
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
