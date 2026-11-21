package config

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"strconv"
	"time"

	"ogs/internal/infrastructure/database"
	"ogs/internal/infrastructure/objectstore"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTP     HTTP
	Database database.Config
	Storage  objectstore.Config
	JWT      JWT
	Admin    Admin
	LogLevel slog.Level
}

type HTTP struct {
	Addr string
}

type JWT struct {
	Secret string
	TTL    time.Duration
}

type Admin struct {
	Email     string
	Password  string
	FirstName string
	LastName  string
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
		Storage: objectstore.Config{
			Endpoint:      getEnv("MINIO_ENDPOINT", "localhost:9000"),
			AccessKey:     os.Getenv("MINIO_ACCESS_KEY"),
			SecretKey:     os.Getenv("MINIO_SECRET_KEY"),
			PublicBucket:  getEnv("MINIO_PUBLIC_BUCKET", "ogs-public"),
			PrivateBucket: getEnv("MINIO_PRIVATE_BUCKET", "ogs-private"),
		},
	}

	useSSL, err := strconv.ParseBool(getEnv("MINIO_USE_SSL", "false"))
	if err != nil {
		return Config{}, fmt.Errorf("MINIO_USE_SSL must be true or false: %w", err)
	}
	cfg.Storage.UseSSL = useSSL
	scheme := "http"
	if useSSL {
		scheme = "https"
	}
	cfg.Storage.PublicURL = getEnv("MINIO_PUBLIC_URL", scheme+"://"+cfg.Storage.Endpoint)

	cfg.JWT.Secret = os.Getenv("JWT_SECRET")
	ttl, err := time.ParseDuration(getEnv("JWT_TTL", "24h"))
	if err != nil || ttl <= 0 {
		return Config{}, errors.New("JWT_TTL must be a positive duration such as 24h or 30m")
	}
	cfg.JWT.TTL = ttl

	cfg.Admin = Admin{
		Email:     os.Getenv("ADMIN_EMAIL"),
		Password:  os.Getenv("ADMIN_PASSWORD"),
		FirstName: getEnv("ADMIN_FIRST_NAME", "OGS"),
		LastName:  getEnv("ADMIN_LAST_NAME", "Administrator"),
	}

	if err := cfg.LogLevel.UnmarshalText([]byte(getEnv("LOG_LEVEL", "info"))); err != nil {
		return Config{}, fmt.Errorf("LOG_LEVEL: %w", err)
	}
	if cfg.Database.Password == "" {
		return Config{}, errors.New("DB_PASSWORD is not set (put it in backend/.env, see .env.example)")
	}
	if cfg.Storage.AccessKey == "" || cfg.Storage.SecretKey == "" {
		return Config{}, errors.New("MINIO_ACCESS_KEY and MINIO_SECRET_KEY are not set (put them in backend/.env, see .env.example)")
	}
	if (cfg.Admin.Email == "") != (cfg.Admin.Password == "") {
		return Config{}, errors.New("set both ADMIN_EMAIL and ADMIN_PASSWORD to seed the first administrator, or neither")
	}
	if len(cfg.JWT.Secret) < 32 {
		return Config{}, errors.New("JWT_SECRET must be at least 32 characters (put it in backend/.env, see .env.example)")
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
