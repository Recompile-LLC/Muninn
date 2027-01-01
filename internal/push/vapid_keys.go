package push

import (
	"errors"
	"io/fs"
	"os"
	"strings"

	"app.recompile.muninn/internal/config"
	"github.com/SherClockHolmes/webpush-go"
)

func ResolveKeys(conf config.Push) (config.Push, error) {
	// Check if keys are already set by environment
	if conf.VAPIDPrivateKey != "" && conf.VAPIDPublicKey != "" {
		return conf, nil
	} else if conf.VAPIDPrivateKey != "" || conf.VAPIDPublicKey != "" {
		return conf, ErrIncompleteVAPIDKeys
	}

	// Check that both file directories are set
	if conf.VAPIDPrivateKeyFile == "" || conf.VAPIDPublicKeyFile == "" {
		return conf, ErrMissingVAPIDKeys
	}

	// Check if keys exist in a file
	private, public, err := loadKeysFromFile(conf.VAPIDPrivateKeyFile, conf.VAPIDPublicKeyFile)
	if err != nil {
		return conf, err
	} else if private != "" && public != "" {
		conf.VAPIDPrivateKey = private
		conf.VAPIDPublicKey = public
		return conf, nil
	}

	private, public, err = webpush.GenerateVAPIDKeys()
	if err != nil {
		return conf, err
	}

	err = saveKeys(private, public, conf.VAPIDPrivateKeyFile, conf.VAPIDPublicKeyFile)
	if err != nil {
		return conf, err
	}

	conf.VAPIDPrivateKey = private
	conf.VAPIDPublicKey = public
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

func saveKeys(private string, public string, privatePath string, publicPath string) error {
	err := os.WriteFile(privatePath, []byte(private), 0600)
	if err != nil {
		return err
	}

	err = os.WriteFile(publicPath, []byte(public), 0600)
	if err != nil {
		return err
	}

	return nil
}
