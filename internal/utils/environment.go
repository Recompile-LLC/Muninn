package utils

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// LoadEnvironmentValue attempts to load a value from the environment then from an _FILE alternative if available.
func LoadEnvironmentValue(key string) (string, error) {
	value := os.Getenv(key)
	if value != "" {
		return value, nil
	}

	// Load _FILE variation
	path := os.Getenv(key + "_FILE")
	if path == "" {
		return "", notInEnvironmentError(key)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("%s: %w", key, err)
	}

	return strings.TrimSpace(string(data)), err
}

func LoadEnvironmentValueOrDefault(key string, def string) (string, error) {
	value, err := LoadEnvironmentValue(key)

	if err != nil {
		if errors.Is(err, ErrNotInEnvironment) {
			return def, nil
		}

		return "", err
	}

	return value, nil
}

func LoadDirectEnvironmentValueOrDefault(key string, def string) string {
	value := os.Getenv(key)
	if value == "" {
		return def
	}
	return value
}
