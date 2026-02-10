package config

import (
	"os"
)

type Config struct {
	DBUser     string
	DBPassword string
	DBName     string
	DBHost     string
	DBPort     string
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func LoadConfig() (*Config, error) {
	return &Config{
		DBUser:     getEnvOrDefault("DB_USER", "capstone_user"),
		DBPassword: getEnvOrDefault("DB_PASSWORD", "capstone123"),
		DBName:     getEnvOrDefault("DB_NAME", "capstone"),
		DBHost:     getEnvOrDefault("DB_HOST", "localhost"),
		DBPort:     getEnvOrDefault("DB_PORT", "5432"),
	}, nil
}
