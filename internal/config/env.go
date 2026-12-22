package config

import (
	"os"

	"github.com/rgmaz/go-url-shortener/internal/helper"
)

func getEnv(key, fallback string) string {
	val, err := getRequiredEnv(key)
	if err != nil {
		return fallback
	}

	return val
}

// getRequiredEnv returns an error if an environment variable is not set or is empty
func getRequiredEnv(key string) (string, error) {
	val, ok := os.LookupEnv(key)
	if !ok || helper.IsEmptyString(val) {
		return "", ErrEnvNotFound{key: key}
	}
	return val, nil
}
