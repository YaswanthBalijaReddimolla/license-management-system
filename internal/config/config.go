package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Server     ServerConfig
	Database   DatabaseConfig
	JWT        JWTConfig
	Logging    LoggingConfig
	Environment string
}

type ServerConfig struct {
	Port string
}

type DatabaseConfig struct {
	URL    string
	Type   string
}

type JWTConfig struct {
	Secret     string
	Expiry     time.Duration
}

type LoggingConfig struct {
	Level string
}

var AppConfig *Config

func Load() error {
	// Load .env file if it exists (ignore error if not found)
	_ = godotenv.Load()

	AppConfig = &Config{
		Server: ServerConfig{
			Port: getEnv("PORT", "8080"),
		},
		Database: DatabaseConfig{
			URL:  getEnv("DATABASE_URL", "./license_management.db"),
			Type: getEnv("DB_TYPE", "sqlite3"),
		},
		JWT: JWTConfig{
			Secret: getEnv("JWT_SECRET", "change-this-secret-in-production"),
			Expiry: time.Duration(getEnvAsInt("JWT_EXPIRY", 3600)) * time.Second,
		},
		Logging: LoggingConfig{
			Level: getEnv("LOG_LEVEL", "info"),
		},
		Environment: getEnv("ENVIRONMENT", "development"),
	}

	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func (c *Config) IsDevelopment() bool {
	return c.Environment == "development"
}

func (c *Config) IsProduction() bool {
	return c.Environment == "production"
}
