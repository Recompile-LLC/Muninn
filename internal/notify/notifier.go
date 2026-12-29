package notify

type Notifier interface {
	Send(n Notification) error
}
