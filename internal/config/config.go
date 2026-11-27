// Package config holds the runtime configuration for the task tracker.
package config

// Config is the internal configuration used by the app.
// It is decoupled from how the values are obtained (flags, env vars, files...).
type Config struct {
	Verbose bool
}

// New returns a Config populated with default values.
func New() *Config {
	return &Config{}
}
