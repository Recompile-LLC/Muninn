package config

import (
	"os"
)

type Push struct {
	Subscriber string

	VAPIDPrivateKey string
	VAPIDPublicKey  string

	VAPIDPrivateKeyFile string
	VAPIDPublicKeyFile  string
}

// loadPush loads all push related Environment Values
// NOTE: The Vapid Keys will not report errors at this step as they are handled by push later.
func loadPush(l *loader, dataDir string) Push {
	return Push{
		Subscriber:          l.loadRequired("MN_PUSH_SUBSCRIBER"),
		VAPIDPrivateKey:     os.Getenv("MN_VAPID_PRIVATE_KEY"),
		VAPIDPublicKey:      os.Getenv("MN_VAPID_PUBLIC_KEY"),
		VAPIDPrivateKeyFile: loadDirectEnvironmentValueOrDefault("MN_VAPID_PRIVATE_KEY_FILE", dataDir+"/.mn_vapid_private_key"),
		VAPIDPublicKeyFile:  loadDirectEnvironmentValueOrDefault("MN_VAPID_PUBLIC_KEY_FILE", dataDir+"/.mn_vapid_public_key"),
	}
}
