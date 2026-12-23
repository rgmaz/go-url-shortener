package database

// ErrUnableToConnect is the error returned when unable to connect to the database
type ErrUnableToConnect struct {
	err error
}

func (e ErrUnableToConnect) Error() string {
	return "postgres: unable to connect to database: " + e.err.Error()
}

// ErrInvalidConfig is the error returned when there is an issue parsing the config
type ErrInvalidConfig struct {
	err error
}

func (e ErrInvalidConfig) Error() string {
	return "postgres: unable to parse config: " + e.err.Error()
}
