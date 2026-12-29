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
		slog.Error("Failed to load VAPID Keys", "Error", err)
		os.Exit(1)
	}

	notifier = wp.Notifier{
		Options: *opt,
	}

	mux := http.NewServeMux()
	wp.RegisterWPHandlers(mux)

	slog.Info("Starting service on port 8080")

	mux.Handle("/", http.FileServer(http.Dir("./web")))
	mux.HandleFunc("POST /notify", handleNotify)

	slog.Info(http.ListenAndServe(":8080", mux).Error())
}

func handleNotify(w http.ResponseWriter, r *http.Request) {
	n := notify.Notification{}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	// err := json.NewDecoder(r.Body).Decode(&n)
	// if err != nil {
	// 	http.Error(w, err.Error(), http.StatusBadRequest)
	// 	return
	// }

	n = notify.Notification{
		Title:   r.FormValue("title"),
		Message: r.FormValue("message"),
		Delay:   5,
	}

	time.Sleep(time.Duration(n.Delay) * time.Second)

	notifier.Send(n)
}
