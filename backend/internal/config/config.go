package config

import (
	"log"

	"github.com/joho/godotenv"
)

// LoadConfig loads the environment variables from .env
func LoadConfig() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, relying on system environment variables")
	}
}
