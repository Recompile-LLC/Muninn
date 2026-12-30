package utils

import (
	"errors"
	"os"
	"strings"
)

// LoadEnvironmentValue attempts to load a value from the environment then from an _FILE alternative if available.
func LoadEnvironmentValue(name string) (string, error) {
	value := os.Getenv(name)
	if value != "" {
		return value, nil
	}

	// Load _FILE variation
	path := os.Getenv(name + "_FILE")
	if path == "" {
		return "", ErrNotInEnvironment
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(data)), err
}

func LoadEnvironmentValueOrDefault(name string, def string) (string, error) {
	value, err := LoadEnvironmentValue(name)

	if err != nil {
		if errors.Is(err, ErrNotInEnvironment) {
			return def, nil
		}

		return "", err
	}

	return value, nil
}
