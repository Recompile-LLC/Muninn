package utils

import (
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
		return "", ErrorNotInEnvironment
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(data)), err
}
