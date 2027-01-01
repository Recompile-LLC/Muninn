package push

import "app.recompile.muninn/internal/notify"

type Payload struct {
	Title   string `json:"title"`
	Message string `json:"message"`
	Link    string `json:"link"`
}

func newPayload(notif notify.Notification) Payload {
	return Payload{
		Title:   notif.Title,
		Message: notif.Body,
	}
}
