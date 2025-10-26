package config

import "github.com/go-project/ChatService/internal/database"

type Config struct{
	Database *database.Config
}

func NewConfig() *Config {
	return &Config{
		Database: &database.Config{
			User:     getEnv("DB_CONFIG_USER", "root"),
			Password: getEnv("DB_CONFIG_PASSWORD", "root"),
			DBName:   getEnv("DB_CONFIG_DBNAME", ""),
			Host:     getEnv("DB_CONFIG_HOST", "localhost"),
			Port:     getEnvAsInt("DB_CONFIG_PORT", 5433),
		},
	}
}