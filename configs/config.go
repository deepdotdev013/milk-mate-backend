package configs

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config holds the application configuration
type Config struct {
	DBName     string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
}

// LoadConfig loads the configuration from environment variables and returns a Config struct
func LoadConfig() *Config {
	// Load environment variables from .env file
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading environment variables: %v", err)
	}

	// Create and return the Config struct with values from environment variables
	return &Config{
		DBName:     getEnv("DB_NAME", "postgres"),
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", ""),
	}
}

// getEnv retrieves the value of the environment variable named by the key.
func getEnv(key, fallBack string) string {
	value := os.Getenv(key)

	// If the value is empty, return the fallback value
	if value == "" {
		return fallBack
	}
	return value
}
