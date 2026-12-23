package config

import (
	"strconv"
	"time"
)

const (
	serverModeKey              = "SERVER_MODE"
	dbURLKey                   = "DATABASE_URL"
	dbMaxConnKey               = "DATABASE_MAX_CONN"
	dbMinConnKey               = "DATABASE_MIN_CONN"
	dbMaxConnLifetimeKey       = "DATABASE_MAX_CONN_LIFETIME_MINUTES"
	dbMaxConnIdleTimeKey       = "DATABASE_MAX_CONN_IDLE_TIME_MINUTES"
	serverAddrKey              = "SERVER_ADDRESS"
	serverReadHeaderTimeoutKey = "SERVER_READ_HEADER_TIMEOUT_SECONDS"
	serverReadTimeoutKey       = "SERVER_READ_TIMEOUT_SECONDS"
	serverWriteTimeoutKey      = "SERVER_WRITE_TIMEOUT_SECONDS"
	serverIdleTimeoutKey       = "SERVER_IDLE_TIMEOUT_SECONDS"
	smtpPasswordKey            = "SMTP_PASSWORD"
	smtpHostKey                = "SMTP_HOST"
	smtpPortKey                = "SMTP_PORT"
	smtpUsernameKey            = "SMTP_USERNAME"
)

// Config holds the configuration values
type Config struct {
	ServerMode              string // "dev" or "prod"
	DBUrl                   string
	DBMaxConn               int
	DBMinConn               int
	DBMaxConnLifetime       time.Duration
	DBMaxConnIdleTime       time.Duration
	ServerAddr              string
	ServerReadHeaderTimeout time.Duration
	ServerReadTimeout       time.Duration
	ServerWriteTimeout      time.Duration
	ServerIdleTimeout       time.Duration
	SMTPPassword            string
	SMTPHost                string
	SMTPPort                int
	SMTPUsername            string
}

// Init initializes the Config struct
//
// Returns ErrErrEnvNotFound if a required environment variable is empty or not set
func Init() (*Config, error) {
	dbURL, err := getRequiredEnv(dbURLKey)
	if err != nil {
		return nil, ErrEnvNotFound{dbURLKey}
	}

	dbMaxConn, err := strconv.Atoi(getEnv(dbMaxConnKey, "25"))
	if err != nil {
		return nil, ErrInvalidEnvType{dbMaxConnKey, "int"}
	}

	dbMinConn, err := strconv.Atoi(getEnv(dbMinConnKey, "5"))
	if err != nil {
		return nil, ErrInvalidEnvType{dbMinConnKey, "int"}
	}

	maxConnLifetime, err := strconv.Atoi(getEnv(dbMaxConnLifetimeKey, "60"))
	if err != nil {
		return nil, ErrInvalidEnvType{dbMaxConnLifetimeKey, "int"}
	}

	maxConnIdleTime, err := strconv.Atoi(getEnv(dbMaxConnIdleTimeKey, "30"))
	if err != nil {
		return nil, ErrInvalidEnvType{dbMaxConnIdleTimeKey, "int"}
	}

	serverReadHeaderTimout, err := strconv.Atoi(getEnv(serverReadHeaderTimeoutKey, "5"))
	if err != nil {
		return nil, ErrInvalidEnvType{serverReadHeaderTimeoutKey, "int"}
	}

	serverReadTimout, err := strconv.Atoi(getEnv(serverReadTimeoutKey, "5"))
	if err != nil {
		return nil, ErrInvalidEnvType{serverReadTimeoutKey, "int"}
	}

	serverWriteTimout, err := strconv.Atoi(getEnv(serverWriteTimeoutKey, "5"))
	if err != nil {
		return nil, ErrInvalidEnvType{serverWriteTimeoutKey, "int"}
	}

	serverIdleTimeout, err := strconv.Atoi(getEnv(serverIdleTimeoutKey, "60"))
	if err != nil {
		return nil, ErrInvalidEnvType{serverIdleTimeoutKey, "int"}
	}

	smtpPassword, err := getRequiredEnv(smtpPasswordKey)
	if err != nil {
		return nil, ErrEnvNotFound{smtpPasswordKey}
	}

	smtpHost, err := getRequiredEnv(smtpHostKey)
	if err != nil {
		return nil, ErrEnvNotFound{smtpHostKey}
	}

	smtpPortStr, err := getRequiredEnv(smtpPortKey)
	if err != nil {
		return nil, ErrEnvNotFound{smtpPortKey}
	}
	smtpPort, err := strconv.Atoi(smtpPortStr)
	if err != nil {
		return nil, ErrInvalidEnvType{smtpPortKey, "int"}
	}

	smtpUsername, err := getRequiredEnv(smtpUsernameKey)
	if err != nil {
		return nil, ErrEnvNotFound{smtpUsernameKey}
	}

	return &Config{
		ServerMode:              getEnv(serverModeKey, "dev"),
		DBUrl:                   dbURL,
		DBMaxConn:               dbMaxConn,
		DBMinConn:               dbMinConn,
		DBMaxConnLifetime:       time.Duration(maxConnLifetime) * time.Minute,
		DBMaxConnIdleTime:       time.Duration(maxConnIdleTime) * time.Minute,
		ServerAddr:              getEnv(serverAddrKey, ":8000"),
		ServerReadHeaderTimeout: time.Duration(serverReadHeaderTimout) * time.Second,
		ServerReadTimeout:       time.Duration(serverReadTimout) * time.Second,
		ServerWriteTimeout:      time.Duration(serverWriteTimout) * time.Second,
		ServerIdleTimeout:       time.Duration(serverIdleTimeout) * time.Second,
		SMTPPassword:            smtpPassword,
		SMTPHost:                smtpHost,
		SMTPPort:                smtpPort,
		SMTPUsername:            smtpUsername,
	}, nil
}
