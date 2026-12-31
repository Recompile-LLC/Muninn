package utils

import (
	"errors"
	"fmt"
)

var ErrNotInEnvironment = errors.New("Value not found in environment")

func notInEnvironmentError(key string) error {
	return fmt.Errorf("%s: %w", key, ErrNotInEnvironment)
}
