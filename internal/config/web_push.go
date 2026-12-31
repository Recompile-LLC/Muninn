package config

import (
	"os"

	"app.recompile.muninn/internal/utils"
)

type WebPush struct {
	WebPushSubscriber string

	VapidPrivateKey string
	VapidPublicKey  string

	VapidPrivateKeyFile string
	VapidPublicKeyFile  string
}

// loadWebPush loads all WebPush related Environment Values
// NOTE: The Vapid Keys will not report errors at this step as they are handled by wp later.
func loadWebPush(l *loader, dataDir string) WebPush {
	return WebPush{
		WebPushSubscriber:   l.loadRequired("MN_WP_SUBSCRIBER"),
		VapidPrivateKey:     os.Getenv("MN_VAPID_PRIVATE_KEY"),
		VapidPublicKey:      os.Getenv("MN_VAPID_PUBLIC_KEY"),
		VapidPrivateKeyFile: utils.LoadDirectEnvironmentValueOrDefault("MN_VAPID_PRIVATE_KEY_FILE", dataDir+"/.mn_vapid_private_key"),
		VapidPublicKeyFile:  utils.LoadDirectEnvironmentValueOrDefault("MN_VAPID_PUBLIC_KEY_FILE", dataDir+"/.mn_vapid_public_key"),
	}
}
