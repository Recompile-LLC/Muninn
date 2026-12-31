package wp

import (
	"app.recompile.muninn/internal/config"
	wp "github.com/SherClockHolmes/webpush-go"
)

type WebPush struct {
	Config config.WebPush
}

func (w WebPush) Options() wp.Options {
	return wp.Options{
		Subscriber:      w.Config.WebPushSubscriber,
		VAPIDPrivateKey: w.Config.VapidPrivateKey,
		VAPIDPublicKey:  w.Config.VapidPublicKey,
	}
}
