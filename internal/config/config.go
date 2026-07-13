package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           string
	JWTSecret      string
	RedisURL       string
	RedisPassword  string
}

func Load() *Config {
	// Load .env if present (ignore error in production)
	_ = godotenv.Load()

	cfg := &Config{
		Port:          os.Getenv("PORT"),
		JWTSecret:     os.Getenv("JWT_SECRET"),
		RedisURL:      os.Getenv("REDIS_URL"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
	}

	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}

	if cfg.Port == "" {
		log.Fatal("PORT is required")
	}

	if cfg.RedisURL == "" {
		log.Fatal("REDIS_URL is required")
	}

	if cfg.RedisPassword == "" {
		log.Fatal("REDIS_PASSWORD is required")
	}

	return cfg
}