package config

// Config holds the configuration values
type Config struct {
	ServerMode string // "dev" or "prod"
}

// Init initializes the Config struct
//
// Returns ErrErrEnvNotFound if a required environment variable is empty or not set
func Init() (*Config, error) {
	return &Config{
		ServerMode: getEnv("SERVER_MODE", "dev"),
	}, nil
}
