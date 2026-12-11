package config

import (
	"flag"
	"os"
)

type Config struct {
	Storage          string
	Address          string
	BaseURL          string
	DatabaseHost     string
	DatabasePort     string
	DatabaseUser     string
	DatabasePassword string
	DatabaseName     string
}

func Load() Config {
	storage := flag.String("storage", "memory", "storage type")
	address := flag.String("addr", ":8080", "server listen address")
	baseURL := flag.String("base", "http://localhost:8080", "base URL for short links")

	flag.Parse()

	return Config{
		Storage:          *storage,
		Address:          *address,
		BaseURL:          *baseURL,
		DatabaseHost:     getEnv("DB_HOST", "localhost"),
		DatabasePort:     getEnv("DB_PORT", "5433"),
		DatabaseUser:     getEnv("DB_USER", "urlshortener"),
		DatabasePassword: getEnv("DB_PASSWORD", "urlshortener"),
		DatabaseName:     getEnv("DB_NAME", "urlshortener"),
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}
