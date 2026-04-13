package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBUser           string
	DBPassword       string
	DBName           string
	DBHost           string
	DBPort           string
	JWTSecret        string
	DefaultUserEmail string
	DefaultUserPass  string
	Port             string
}

func LoadConfig() *Config {
	// Try to load from .env (relative to backend/ directory)
	if err := godotenv.Load(".env"); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	return &Config{
		DBUser:           os.Getenv("DB_USER"),
		DBPassword:       os.Getenv("DB_PASSWORD"),
		DBName:           os.Getenv("DB_NAME"),
		DBHost:           os.Getenv("DB_HOST"),
		DBPort:           os.Getenv("DB_PORT"),
		JWTSecret:        os.Getenv("JWT_SECRET"),
		DefaultUserEmail: os.Getenv("DEFAULT_USER_EMAIL"),
		DefaultUserPass:  os.Getenv("DEFAULT_USER_PASSWORD"),
		Port:             os.Getenv("PORT"),
	}
}
