package wp

import "errors"

var ErrSubscriptionInvalid = errors.New("Subscription has been invalidated")
var ErrVapidDenied = errors.New("VAPID Keys or Subscriber Rejected")
var ErrNotificationTooLarge = errors.New("WebPush Notification size overloaded")
var ErrWPServerError = errors.New("WebPush Server is Busy or Down")
var ErrMissingVapidConfiguration = errors.New("Missing VAPID Key Configuration")
var ErrMismatchedVapidConfiguration = errors.New("Only one VAPID key is set in the Environment.")
