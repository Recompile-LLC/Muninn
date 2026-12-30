package wp

import (
	"encoding/json"
	"fmt"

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

	response, err := webpush.SendNotification(bytes, &UserSub, &s.Options)
	if err != nil {
		return err
	}

	defer response.Body.Close()

	switch response.StatusCode {
	case 200, 201:
		// Valid
	case 401, 403:
		return ErrVapidDenied
	case 404, 410:
		return ErrSubscriptionInvalid
	case 413:
		return ErrNotificationTooLarge
	case 429, 500:
		return ErrWPServerError
	default:
		return fmt.Errorf("Unexpected Response From WebPush Service: %d", response.StatusCode)
	}

	return nil
}
