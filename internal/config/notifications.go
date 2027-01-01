package config

import "errors"

type Notifications struct {
	BodyLength int
}

func loadNotifications(l *loader) Notifications {

	bodyLen := l.loadIntOrDefault("MN_BODY_CHARACTER_LIMIT", 500)
	if bodyLen < 1 {
		l.errors = append(l.errors, errors.New("MN_BODY_CHARACTER_LIMIT exceeds range, value must be greater than 0"))
	}

	return Notifications{
		BodyLength: bodyLen,
	}
}
