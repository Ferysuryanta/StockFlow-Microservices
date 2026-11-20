package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	ServerPort  string
}

func Load() (*Config, error) {
	// Load root .env file.
	_ = godotenv.Load("../../.env")

	host := getEnv("CATALOG_DB_HOST", "localhost")
	port := getEnv("POSTGRES_HOST_PORT", "55432")
	user := os.Getenv("CATALOG_DB_USER")
	password := os.Getenv("CATALOG_DB_PASSWORD")
	database := getEnv("CATALOG_DB", "catalog_db")

	if user == "" || password == "" {
		return nil, fmt.Errorf("catalog database credentials are required")
	}

	databaseURL := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		user,
		password,
		host,
		port,
		database,
	)

	return &Config{
		DatabaseURL: databaseURL,
		ServerPort:  getEnv("CATALOG_SERVER_PORT", "8081"),
	}, nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
