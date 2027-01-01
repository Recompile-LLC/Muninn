package push

import (
	"app.recompile.muninn/internal/config"
	"github.com/SherClockHolmes/webpush-go"
)

type Handler struct {
	Config config.Push
}

func (h Handler) Options() webpush.Options {
	return webpush.Options{
		Subscriber:      h.Config.Subscriber,
		VAPIDPrivateKey: h.Config.VAPIDPrivateKey,
		VAPIDPublicKey:  h.Config.VAPIDPublicKey,
	}
}
