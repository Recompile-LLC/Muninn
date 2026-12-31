package wp

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/SherClockHolmes/webpush-go"
	"github.com/go-chi/chi/v5"
)

var UserSub webpush.Subscription

func (web WebPush) RegisterWPHandlers(router chi.Router) {
	router.HandleFunc("GET /vapid_public_key", web.handleVapidPublicKey)
	router.HandleFunc("POST /subscribe", web.handleSubscribe)
}

func (web WebPush) handleVapidPublicKey(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, web.Config.VapidPublicKey)
}

func (web WebPush) handleSubscribe(w http.ResponseWriter, r *http.Request) {
	s := webpush.Subscription{}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	err := json.NewDecoder(r.Body).Decode(&s)
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			http.Error(w, tooBig.Error(), http.StatusRequestEntityTooLarge)
			return
		}

		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Verify Subscription
	if s.Endpoint == "" || s.Keys.Auth == "" || s.Keys.P256dh == "" {
		http.Error(w, "Invalid Subscription", http.StatusBadRequest)
		return
	}

	UserSub = s
}
