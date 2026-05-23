package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerAddress      string
	LogLevel           string
	DbConnectionString string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		ServerAddress:      getEnv("SERVER_ADDRESS", ":8080"),
		LogLevel:           getEnv("LOG_LEVEL", "info"),
		DbConnectionString: getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/org_structure_api_db?sslmode=disable"),
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.ServerAddress == "" {
		return fmt.Errorf("SERVER_ADDRESS cannot be empty")
	}

	if c.DbConnectionString == "" {
		return fmt.Errorf("DATABASE_URL cannot be empty")
	}

	return nil
}

func getEnv(key string, defaultValue string) string {
	value := os.Getenv(key)

	if value == "" {
		return defaultValue
	}

	return value
}