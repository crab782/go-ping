package config

import (
	"os"
	"strconv"
)

type Config struct {
	DatabasePath  string
	ServerPort    int
	FrontendURL   string
	OUIFilePath   string
}

func GetDefaultConfig() *Config {
	return &Config{
		DatabasePath:  "data/app.db",
		ServerPort:    8080,
		FrontendURL:   "http://localhost:5173",
		OUIFilePath:   "data/oui.txt",
	}
}

func LoadConfig() *Config {
	cfg := GetDefaultConfig()

	if dbPath := os.Getenv("DB_PATH"); dbPath != "" {
		cfg.DatabasePath = dbPath
	}

	if serverPort := os.Getenv("SERVER_PORT"); serverPort != "" {
		if port, err := strconv.Atoi(serverPort); err == nil && port > 0 {
			cfg.ServerPort = port
		}
	}

	if frontendURL := os.Getenv("FRONTEND_URL"); frontendURL != "" {
		cfg.FrontendURL = frontendURL
	}

	if ouiFilePath := os.Getenv("OUI_FILE_PATH"); ouiFilePath != "" {
		cfg.OUIFilePath = ouiFilePath
	}

	return cfg
}
