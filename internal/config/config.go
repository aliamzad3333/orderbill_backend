package config

import (
	"os"
	"strconv"
)

// ServerConfig holds all server-related configuration
type ServerConfig struct {
	Port    string
	GinMode string
}

// MongoConfig holds all MongoDB-related configuration
type MongoConfig struct {
	URI            string
	DatabaseName   string
	UserCollection string
}

// JWTConfig holds all JWT-related configuration
type JWTConfig struct {
	SecretKey   string
	ExpiryHours int
}

// Config holds all configuration settings
type Config struct {
	Server ServerConfig
	Mongo  MongoConfig
	JWT    JWTConfig
}

// LoadConfig loads all configuration from environment variables
func LoadConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port:    getEnvOrDefault("PORT", "8081"),
			GinMode: getEnvOrDefault("GIN_MODE", "debug"),
		},
		Mongo: MongoConfig{
			URI:            getEnvOrDefault("MONGO_URI", "mongodb://localhost:27017"),
			DatabaseName:   getEnvOrDefault("DB_NAME", "billmanagementsystem"),
			UserCollection: getEnvOrDefault("USER_COLLECTION", "users"),
		},
		JWT: JWTConfig{
			SecretKey:   getEnvOrDefault("JWT_SECRET", "your-super-secret-key-change-in-production"),
			ExpiryHours: getEnvIntOrDefault("TOKEN_EXPIRY_HOURS", 24),
		},
	}
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvIntOrDefault(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
