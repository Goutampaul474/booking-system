package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBUser string
	DBPass string
	DBHost string
	DBPort string
	DBName string
}

var AppConfig *Config

func LoadConfig() {
	// Load .env file (ignore error if not present)
	_ = godotenv.Load()

	AppConfig = &Config{
		DBUser: getEnv("DB_USER", ""),
		DBPass: getEnv("DB_PASS", ""), // can be empty
		DBHost: getEnv("DB_HOST", "127.0.0.1"),
		DBPort: getEnv("DB_PORT", "3306"),
		DBName: getEnv("DB_NAME", "booking_db"),
	}

	// Validate required fields (except password)
	if AppConfig.DBUser == "" {
		log.Fatal("❌ DB_USER is required")
	}
}

func getEnv(key, defaultVal string) string {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	return val
}