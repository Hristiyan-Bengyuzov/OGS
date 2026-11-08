package database

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"

	"github.com/jackc/pgx/v5"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

func ConfigFromEnv() (Config, error) {
	cfg := Config{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "5432"),
		User:     getEnv("DB_USER", "postgres"),
		Password: os.Getenv("DB_PASSWORD"),
		Name:     getEnv("DB_NAME", "ogs"),
		SSLMode:  getEnv("DB_SSLMODE", "disable"),
	}
	if cfg.Password == "" {
		return cfg, errors.New("DB_PASSWORD is not set (put it in backend/.env, see .env.example)")
	}
	return cfg, nil
}

func (c Config) DSN(dbName string) string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.User, c.Password),
		Host:     net.JoinHostPort(c.Host, c.Port),
		Path:     "/" + dbName,
		RawQuery: url.Values{"sslmode": {c.SSLMode}}.Encode(),
	}
	return u.String()
}

func Open(cfg Config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.DSN(cfg.Name)), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("connect to database %q on %s:%s as %q: %w", cfg.Name, cfg.Host, cfg.Port, cfg.User, err)
	}
	return db, nil
}

func EnsureDatabase(cfg Config) (created bool, err error) {
	admin, err := gorm.Open(postgres.Open(cfg.DSN("postgres")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return false, fmt.Errorf("connect to PostgreSQL on %s:%s as %q: %w", cfg.Host, cfg.Port, cfg.User, err)
	}
	if sqlDB, err := admin.DB(); err == nil {
		defer sqlDB.Close()
	}

	var exists bool
	if err := admin.Raw("SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = ?)", cfg.Name).Scan(&exists).Error; err != nil {
		return false, fmt.Errorf("check if database %q exists: %w", cfg.Name, err)
	}
	if exists {
		return false, nil
	}

	if err := admin.Exec("CREATE DATABASE " + pgx.Identifier{cfg.Name}.Sanitize()).Error; err != nil {
		return false, fmt.Errorf("create database %q: %w", cfg.Name, err)
	}
	return true, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
