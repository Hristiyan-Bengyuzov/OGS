package config

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"

	"ogs/internal/infrastructure/database"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTP     HTTP
	Database database.Config
	LogLevel slog.Level
}

type HTTP struct {
	Addr string
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("read .env: %w", err)
	}

	cfg := Config{
		HTTP: HTTP{
			Addr: getEnv("HTTP_ADDR", ":8080"),
		},
		Database: database.Config{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: os.Getenv("DB_PASSWORD"),
			Name:     getEnv("DB_NAME", "ogs"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
	}

	if err := cfg.LogLevel.UnmarshalText([]byte(getEnv("LOG_LEVEL", "info"))); err != nil {
		return Config{}, fmt.Errorf("LOG_LEVEL: %w", err)
	}
	if cfg.Database.Password == "" {
		return Config{}, errors.New("DB_PASSWORD is not set (put it in backend/.env, see .env.example)")
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
