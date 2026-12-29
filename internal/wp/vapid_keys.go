package wp

import (
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"strings"

	wp "github.com/SherClockHolmes/webpush-go"
)

var vapidKeys VAPIDKeys

type VAPIDKeys struct {
	PrivateKey string `json:"vapid_private_key"`
	PublicKey  string `json:"vapid_public_key"`
}

func (v VAPIDKeys) isEmpty() bool {
	return v.PrivateKey == "" || v.PublicKey == ""
}

// LoadVAPIDKeys loads or generates VAPID Keys. Checks Environment, then Files, finally creating and saving new ones.
// if none can be found.
func LoadVAPIDKeys() (VAPIDKeys, error) {

	if !vapidKeys.isEmpty() {
		return vapidKeys, nil
	}

	// Check Environment
	keys := loadKeysFromEnvironment()
	if !keys.isEmpty() {
		vapidKeys = keys
		return keys, nil
	}

	// Check Files
	keys, err := loadKeysFromFile()
	if err != nil {
		return VAPIDKeys{}, err
	} else if !keys.isEmpty() {
		vapidKeys = keys
		return keys, nil
	}

	slog.Info("Creating new VAPIDKeys")

	// Create new Keys
	keys, err = createKeys()
	if err != nil {
		return VAPIDKeys{}, err
	}

	// Save the newly created keys
	err = saveKeys(keys)
	if err != nil {
		return VAPIDKeys{}, err
	}

	vapidKeys = keys
	return keys, nil
}

func loadKeysFromEnvironment() VAPIDKeys {
	return VAPIDKeys{
		PrivateKey: os.Getenv("MN_VAPID_PRIVATE_KEY"),
		PublicKey:  os.Getenv("MN_VAPID_PUBLIC_KEY"),
	}
}

func loadKeysFromFile() (VAPIDKeys, error) {
	privatePath, publicPath := keyFileDirs()

	privateData, err := os.ReadFile(privatePath)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return VAPIDKeys{}, err
	}

	publicData, err := os.ReadFile(publicPath)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return VAPIDKeys{}, err
	}

	return VAPIDKeys{
		PrivateKey: strings.TrimSpace(string(privateData)),
		PublicKey:  strings.TrimSpace(string(publicData)),
	}, nil
}

func createKeys() (VAPIDKeys, error) {
	private, public, err := wp.GenerateVAPIDKeys()

	if err != nil {
		return VAPIDKeys{}, err
	}

	return VAPIDKeys{
		PrivateKey: private,
		PublicKey:  public,
	}, nil
}

func saveKeys(keys VAPIDKeys) error {
	privateDir, publicDir := keyFileDirs()

	err := os.WriteFile(privateDir, []byte(keys.PrivateKey), 0600)
	if err != nil {
		return err
	}

	err = os.WriteFile(publicDir, []byte(keys.PublicKey), 0600)
	if err != nil {
		return err
	}

	return nil
}

// keyFileDirs Gets locations for secret vapid key files, providing a default if overrides are not found.
func keyFileDirs() (private string, public string) {
	privatePath := os.Getenv("MN_VAPID_PRIVATE_KEY_FILE")
	if privatePath == "" {
		privatePath = "/data/.mn_vapid_private_key"
	}

	publicPath := os.Getenv("MN_VAPID_PUBLIC_KEY_FILE")
	if publicPath == "" {
		publicPath = "/data/.mn_vapid_public_key"
	}

	return privatePath, publicPath
}
