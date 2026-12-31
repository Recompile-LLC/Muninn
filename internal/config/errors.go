package config

import (
	"errors"
	"fmt"
)

var ErrEmptyEnvironmentValue = errors.New("Key was provided with an empty value")

func emptyEnvironmentValueError(key string) error {
	return fmt.Errorf("%s: %w", key, ErrEmptyEnvironmentValue)
}

var ErrExpectedInteger = errors.New("Key was provided with a non-integer value")

func expectedIntegerValueError(key string) error {
	return fmt.Errorf("%s: %w", key, ErrExpectedInteger)
}
