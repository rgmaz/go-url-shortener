package config

import (
	"strconv"
	"time"
)

const (
	serverModeKey        = "SERVER_MODE"
	dbURLKey             = "DATABASE_URL"
	dbMaxConnKey         = "DATABASE_MAX_CONN"
	dbMinConnKey         = "DATABASE_MIN_CONN"
	dbMaxConnLifetimeKey = "DATABASE_MAX_CONN_LIFETIME_MINUTES"
	dbMaxConnIdleTimeKey = "DATABASE_MAX_CONN_IDLE_TIME_MINUTES"
)

// Config holds the configuration values
type Config struct {
	ServerMode        string // "dev" or "prod"
	DBUrl             string
	DBMaxConn         int
	DBMinConn         int
	DBMaxConnLifetime time.Duration
	DBMaxConnIdleTime time.Duration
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

	return &Config{
		ServerMode:        getEnv(serverModeKey, "dev"),
		DBUrl:             dbURL,
		DBMaxConn:         dbMaxConn,
		DBMinConn:         dbMinConn,
		DBMaxConnLifetime: time.Duration(maxConnLifetime) * time.Minute,
		DBMaxConnIdleTime: time.Duration(maxConnIdleTime) * time.Minute,
	}, nil
}
