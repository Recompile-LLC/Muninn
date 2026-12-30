package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"app.recompile.muninn/internal/notify"
	"app.recompile.muninn/internal/wp"
)

var notifier notify.Notifier

func main() {
	opt, err := wp.LoadPWAOptions()
	if err != nil {
		slog.Error("Failed to load Required WebPush Information", "Error", err)
		os.Exit(1)
	}

	notifier = wp.Notifier{
		Options: *opt,
	}

	mux := http.NewServeMux()
	wp.RegisterWPHandlers(mux)

	port := os.Getenv("MN_PORT")
	if port == "" {
		port = "8080"
	}

	slog.Info("Starting service on port " + port)

	mux.Handle("/", http.FileServer(http.Dir("./web")))
	mux.HandleFunc("POST /notify", handleNotify)

	slog.Info(http.ListenAndServe(":"+port, mux).Error())
}

func handleNotify(w http.ResponseWriter, r *http.Request) {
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

	err := notifier.Send(n)
	if err != nil {
		slog.Error("Error sending message: ", "error", err.Error())
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
}
