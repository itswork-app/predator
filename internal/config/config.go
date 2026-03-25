package config

import (
	"os"
	"github.com/joho/godotenv"
)

type Config struct {
	RPC_URL         string
	PRIVATE_KEY     string
	ADMIN_KEY       string
	TELEGRAM_TOKEN  string
	OWNER_ID        string
	DB_PATH         string
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load() // Ignore error if .env doesn't exist

	return &Config{
		RPC_URL:        os.Getenv("RPC_URL"),
		PRIVATE_KEY:    os.Getenv("PRIVATE_KEY"),
		ADMIN_KEY:      os.Getenv("ADMIN_KEY"),
		TELEGRAM_TOKEN: os.Getenv("TELEGRAM_TOKEN"),
		OWNER_ID:       os.Getenv("OWNER_ID"),
		DB_PATH:        os.Getenv("DB_PATH"),
	}, nil
}
