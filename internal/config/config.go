// Package config loads and exposes application configuration from environment
// variables.  Values are read from internal/config/.env via godotenv.
package config

import (
	"os"

	"github.com/joho/godotenv"
)

// AppConfig holds the runtime settings needed to connect to the database.
type AppConfig struct {
	Host   string // DB server hostname or IP
	DBName string // target PostgreSQL database name
	User   string // PostgreSQL username
}

// GetAppConfig reads internal/config/.env and returns a populated AppConfig.
// It panics if the file cannot be loaded, which surfaces misconfiguration
// immediately at startup rather than failing silently later.
func GetAppConfig() *AppConfig {
	err := godotenv.Load("internal/config/.env")
	if err != nil {
		panic("error loading app config")
	}
	return &AppConfig{
		Host:   os.Getenv("HOST"),
		DBName: os.Getenv("DBNAME"),
		User:   os.Getenv("USER"),
	}
}
