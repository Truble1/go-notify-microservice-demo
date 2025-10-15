package config

import (
	"os"
)

// Config holds all configuration values for the API service
type Config struct {
	KafkaBroker string
	ServerPort  string
}

// LoadConfig reads configuration from environment variables with defaults
func LoadConfig() *Config {
	config := &Config{
		KafkaBroker: getEnvOrDefault("KAFKA_BROKER", "localhost:9092"),
		ServerPort:  getEnvOrDefault("SERVER_PORT", "8080"),
	}

	return config
}

// getEnvOrDefault returns environment variable value or default if not set
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
