package wp

import (
	"app.recompile.muninn/internal/utils"
	"github.com/SherClockHolmes/webpush-go"
)

func LoadPWAOptions() (*webpush.Options, error) {
	keys, err := LoadVAPIDKeys()
	if err != nil {
		return nil, err
	}

	subscriber, err := utils.LoadEnvironmentValue("MN_WP_SUBSCRIBER")
	if err != nil {
		return nil, err
	}

	return &webpush.Options{
		Subscriber:      subscriber,
		VAPIDPublicKey:  keys.PublicKey,
		VAPIDPrivateKey: keys.PrivateKey,
	}, nil
}
