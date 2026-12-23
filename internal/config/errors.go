package config

// ErrEnvNotFound is the error returned when a required environment variable
// is empty or not set
type ErrEnvNotFound struct {
	key string
}

func (e ErrEnvNotFound) Error() string {
	return "config: required environement variable " + e.key + " not set or empty"
}

// ErrInvalidEnvType is the error when an environment variable is the wrong type
type ErrInvalidEnvType struct {
	key          string
	requiredType string
}

func (e ErrInvalidEnvType) Error() string {
	return "config: invalid type on environment variable " + e.key + ", type must be " + e.requiredType
}
