package config

import (
	"fmt"
)

// ErrEnvNotFound is the error returned when a required environment variable
// is empty or not set
type ErrEnvNotFound struct {
	key string
}

func (e ErrEnvNotFound) Error() string {
	return fmt.Sprintf("config: reqired environement variable %q not set or empty", e.key)
}
