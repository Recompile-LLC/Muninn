package push

import "errors"

var ErrSubscriptionInvalid = errors.New("Subscription has been invalidated")
var ErrVAPIDRejected = errors.New("VAPID Keys or Subscriber Rejected")
var ErrPayloadTooLarge = errors.New("WebPush Notification size overloaded")
var ErrPushServiceUnavailable = errors.New("WebPush Server is Busy or Down")
var ErrMissingVAPIDKeys = errors.New("Missing VAPID Key Configuration")
var ErrIncompleteVAPIDKeys = errors.New("Only one VAPID key is set in the Environment.")
