package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port        string
	LogLevel    string
	BaseURL     string
	RedisAddr   string
	DatabaseURL string
	RateLimit   int
}

func Load() (*Config, error) {
	c := &Config{
		Port:        getEnv("PORT", "8080"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),
		BaseURL:     getEnv("BASE_URL", "http://localhost:8080"),
		RedisAddr:   getEnv("REDIS_ADDR", "localhost:6379"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/shortener?sslmode=disable"),
	}
	rateLimit, err := strconv.Atoi(getEnv("RATE_LIMIT_PER_MIN", "60"))
	if err != nil {
		return nil, err
	}
	c.RateLimit = rateLimit
	return c, nil
}

func getEnv(key, fallBack string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallBack
}
