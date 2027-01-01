package config

import (
	"errors"
	"fmt"
)

var ErrEmptyValue = errors.New("Key was provided with an empty value")

func emptyValueError(key string) error {
	return fmt.Errorf("%s: %w", key, ErrEmptyValue)
}

var ErrNotInteger = errors.New("Key was provided with a non-integer value")

func notIntegerError(key string) error {
	return fmt.Errorf("%s: %w", key, ErrNotInteger)
}

var errNotInEnvironment = errors.New("Value not found in environment")

func notInEnvironmentError(key string) error {
	return fmt.Errorf("%s: %w", key, errNotInEnvironment)
}
