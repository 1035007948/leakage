package config

import (
	"os"
)

type Config struct {
	DatabasePath string
	ServerPort   string
	Environment  string
}

func LoadConfig() *Config {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./leakage.db"
	}

	serverPort := os.Getenv("SERVER_PORT")
	if serverPort == "" {
		serverPort = "8080"
	}

	env := os.Getenv("ENVIRONMENT")
	if env == "" {
		env = "development"
	}

	return &Config{
		DatabasePath: dbPath,
		ServerPort:   serverPort,
		Environment:  env,
	}
}
