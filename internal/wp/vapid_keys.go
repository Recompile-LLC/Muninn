package wp

import (
	"errors"
	"io/fs"
	"os"
	"strings"

	"app.recompile.muninn/internal/config"
	wp "github.com/SherClockHolmes/webpush-go"
)

func NewConfig(conf config.WebPush) (config.WebPush, error) {
	// Check if keys are already set by environment
	if conf.VapidPrivateKey != "" && conf.VapidPublicKey != "" {
		return conf, nil
	} else if conf.VapidPrivateKey != "" || conf.VapidPublicKey != "" {
		return conf, ErrMismatchedVapidConfiguration
	}

	// Check that both file directories are set
	if conf.VapidPrivateKeyFile == "" || conf.VapidPublicKeyFile == "" {
		return conf, ErrMissingVapidConfiguration
	}

	// Check if keys exist in a file
	private, public, err := loadKeysFromFile(conf.VapidPrivateKeyFile, conf.VapidPublicKeyFile)
	if err != nil {
		return conf, err
	} else if private != "" && public != "" {
		conf.VapidPrivateKey = private
		conf.VapidPublicKey = public
		return conf, nil
	}

	private, public, err = wp.GenerateVAPIDKeys()
	if err != nil {
		return conf, err
	}

	err = saveKeys(private, public, conf.VapidPrivateKeyFile, conf.VapidPublicKeyFile)
	if err != nil {
		return conf, err
	}

	conf.VapidPrivateKey = private
	conf.VapidPublicKey = public
	return conf, err
}

func loadKeysFromFile(privatePath string, publicPath string) (private string, public string, err error) {
	privateData, err := os.ReadFile(privatePath)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", "", err
	}

	publicData, err := os.ReadFile(publicPath)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", "", err
	}

	return strings.TrimSpace(string(privateData)),
		strings.TrimSpace(string(publicData)),
		nil
}

func saveKeys(private string, public string, privateDir string, publicDir string) error {
	err := os.WriteFile(privateDir, []byte(private), 0600)
	if err != nil {
		return err
	}

	err = os.WriteFile(publicDir, []byte(public), 0600)
	if err != nil {
		return err
	}

	return nil
}
