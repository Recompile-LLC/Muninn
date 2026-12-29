package wp

import "app.recompile.muninn/internal/notify"

type Notification struct {
	Title   string `json:"title"`
	Message string `json:"message"`
	Link    string `json:"link"`
}

func NotificationFromNotify(notif notify.Notification) Notification {
	return Notification{
		Title:   notif.Title,
		Message: notif.Message,
	}
}
