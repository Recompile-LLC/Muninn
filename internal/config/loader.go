package config

import (
	"errors"
	"strconv"

	"app.recompile.muninn/internal/utils"
)

type loader struct {
	errors []error
}

func (l *loader) loadIntOrDefault(key string, def int) int {
	strValue, err := utils.LoadEnvironmentValue(key)

	if err != nil {
		if errors.Is(err, utils.ErrNotInEnvironment) {
			return def
		}

		l.errors = append(l.errors, err)
		return def
	}

	value, err := strconv.Atoi(strValue)
	if err != nil {
		l.errors = append(l.errors, expectedIntegerValueError(key))
		return def
	}

	return value
}

func (l *loader) loadRequired(key string) string {
	value, err := utils.LoadEnvironmentValue(key)

	if err != nil {
		l.errors = append(l.errors, err)
	} else if value == "" {
		l.errors = append(l.errors, emptyEnvironmentValueError(key))
	}

	return value
}

func (l *loader) loadOrDefault(key string, def string) string {
	value, err := utils.LoadEnvironmentValue(key)

	if err != nil {
		if errors.Is(err, utils.ErrNotInEnvironment) {
			return def
		}

		l.errors = append(l.errors, err)
		return ""
	}

	return value
}

func (l *loader) err() error {
	return errors.Join(l.errors...)
}
