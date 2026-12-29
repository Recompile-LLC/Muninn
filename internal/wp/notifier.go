package wp

import (
	"encoding/json"

	"app.recompile.muninn/internal/notify"
	"github.com/SherClockHolmes/webpush-go"
)

type Notifier struct {
	Options webpush.Options
}

func (s Notifier) Send(n notify.Notification) error {
	notification := NotificationFromNotify(n)
	bytes, err := json.Marshal(notification)
	if err != nil {
		return err
	}

	_, err = webpush.SendNotification(bytes, &UserSub, &s.Options)
	if err != nil {
		return err
	}

	return nil
}
