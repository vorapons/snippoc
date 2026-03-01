package config

import (
	"os"
	"fmt"
	"time"
)

// Config holds the application configuration
type Config struct {
	MongoURI        string
	MongoDBName     string
	MongoCollection string
	DefaultTTLDays  int
	ServerPort      string
	BaseURL         string
	Timezone        *time.Location
}

// Example of Timezone Example: TIMEZONE=America/New_York or TIMEZONE=Europe/London

// LoadConfig loads configuration from environment variables or uses defaults
func LoadConfig() *Config {
	// Load timezone (default to GMT+7 / Asia/Bangkok)
	tzName := getEnv("TIMEZONE", "Asia/Bangkok")
	location, err := time.LoadLocation(tzName)
	if err != nil {
		// Fallback to UTC if timezone fails to load
		location = time.UTC
	}

	return &Config{
		// MongoURI:     getEnv("MONGO_URI", "xxxxx",
		MongoURI:        getEnv("MONGO_URI", "mongodb+srv://s"),
		MongoDBName:     getEnv("MONGO_DB_NAME", "sniptest"),
		MongoCollection: getEnv("MONGO_COLLECTION", "snips"),
		DefaultTTLDays:  3,
		ServerPort:      fmt.Sprintf(":%s", getEnv("PORT", "3456")),
		BaseURL:         getEnv("BASE_URL", "http://localhost:3456"), // use for link creation
		Timezone:        location,
	}
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
