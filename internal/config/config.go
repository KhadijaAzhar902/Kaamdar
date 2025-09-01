// Package config reads the settings of Kaamdar from the environment.
package config

import "errors"

// Config holds the settings shared by all commands.
type Config struct {
	DatabaseURL string
}

// Load reads the settings. getenv is usually os.Getenv.
func Load(getenv func(string) string) (Config, error) {
	c := Config{DatabaseURL: getenv("KAAMDAR_DATABASE_URL")}
	if c.DatabaseURL == "" {
		return Config{}, errors.New("set KAAMDAR_DATABASE_URL to the address of a PostgreSQL database")
	}
	return c, nil
}
