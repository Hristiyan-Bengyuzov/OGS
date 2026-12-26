package config

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"time"

	"ogs/internal/infrastructure/database"
	"ogs/internal/infrastructure/jev"
	"ogs/internal/infrastructure/objectstore"
	"ogs/internal/infrastructure/payment"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTP     HTTP
	Database database.Config
	Storage  objectstore.Config
	Stripe   payment.Config
	VATRate  int
	Jev      jev.Config
	JWT      JWT
	Admin    Admin
	LogLevel slog.Level
}

type HTTP struct {
	Addr           string
	TrustedProxies []string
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
		Stripe: payment.Config{
			SecretKey:     os.Getenv("STRIPE_SECRET_KEY"),
			WebhookSecret: os.Getenv("STRIPE_WEBHOOK_SECRET"),
			SuccessURL:    getEnv("STRIPE_SUCCESS_URL", "http://localhost:5173/checkout?session_id={CHECKOUT_SESSION_ID}"),
			CancelURL:     getEnv("STRIPE_CANCEL_URL", "http://localhost:5173/checkout?cancelled=true"),
		},
	}

	proxies, err := parsePrefixes(os.Getenv("TRUSTED_PROXIES"))
	if err != nil {
		return Config{}, err
	}
	cfg.HTTP.TrustedProxies = proxies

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

	vatRate, err := strconv.Atoi(getEnv("VAT_RATE", "2000"))
	if err != nil || vatRate < 0 || vatRate > 10000 {
		return Config{}, errors.New("VAT_RATE must be a whole number of basis points from 0 to 10000 (2000 = 20%)")
	}
	cfg.VATRate = vatRate

	jevTimeout, err := time.ParseDuration(getEnv("TYPESAFE_TIMEOUT", "10s"))
	if err != nil || jevTimeout <= 0 {
		return Config{}, errors.New("TYPESAFE_TIMEOUT must be a positive duration such as 10s")
	}
	cfg.Jev = jev.Config{
		APIKey:  os.Getenv("TYPESAFE_API_KEY"),
		BaseURL: getEnv("TYPESAFE_BASE_URL", "https://api.typesafe.ai"),
		Model:   getEnv("TYPESAFE_DEFAULT_MODEL", "jev-latest"),
		Timeout: jevTimeout,
	}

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
	if (cfg.Stripe.SecretKey == "") != (cfg.Stripe.WebhookSecret == "") {
		return Config{}, errors.New("set both STRIPE_SECRET_KEY and STRIPE_WEBHOOK_SECRET to take payments, or neither to run without them")
	}
	if (cfg.Admin.Email == "") != (cfg.Admin.Password == "") {
		return Config{}, errors.New("set both ADMIN_EMAIL and ADMIN_PASSWORD to seed the first administrator, or neither")
	}
	if len(cfg.JWT.Secret) < 32 {
		return Config{}, errors.New("JWT_SECRET must be at least 32 characters (put it in backend/.env, see .env.example)")
	}
	return cfg, nil
}

func parsePrefixes(list string) ([]string, error) {
	var prefixes []string
	for _, value := range strings.Split(list, ",") {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, err := netip.ParsePrefix(value); err != nil {
			return nil, fmt.Errorf("TRUSTED_PROXIES must be a comma-separated list of networks such as 10.0.0.0/8: %w", err)
		}
		prefixes = append(prefixes, value)
	}
	return prefixes, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
