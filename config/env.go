package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// LoadEnv loads environment variables from a .env file.
func LoadEnv() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using defaults")
	}
}

// GetEnv retrieves the value of the environment variable named by the key.
func GetEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

// InitLogger sets up a basic logger (can be expanded later if needed)
func InitLogger() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}
