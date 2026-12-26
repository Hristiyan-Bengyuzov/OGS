package config

import (
	"slices"
	"testing"
)

func setRequired(t *testing.T) {
	t.Helper()
	for key, value := range map[string]string{
		"DB_PASSWORD":           "test",
		"MINIO_ACCESS_KEY":      "test",
		"MINIO_SECRET_KEY":      "test-test",
		"JWT_SECRET":            "0123456789abcdef0123456789abcdef",
		"JWT_TTL":               "",
		"MINIO_USE_SSL":         "",
		"STRIPE_SECRET_KEY":     "",
		"STRIPE_WEBHOOK_SECRET": "",
		"ADMIN_EMAIL":           "",
		"ADMIN_PASSWORD":        "",
		"VAT_RATE":              "",
		"LOG_LEVEL":             "",
		"TYPESAFE_TIMEOUT":      "",
		"TRUSTED_PROXIES":       "",
	} {
		t.Setenv(key, value)
	}
}

func TestLoad(t *testing.T) {
	setRequired(t)
	t.Setenv("TRUSTED_PROXIES", "10.0.0.0/8, 192.168.0.0/16")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"10.0.0.0/8", "192.168.0.0/16"}; !slices.Equal(cfg.HTTP.TrustedProxies, want) {
		t.Errorf("got trusted proxies %v", cfg.HTTP.TrustedProxies)
	}
	if cfg.VATRate != 2000 {
		t.Errorf("got VAT rate %d", cfg.VATRate)
	}
}

func TestLoadRejectsBadSettings(t *testing.T) {
	for key, value := range map[string]string{
		"DB_PASSWORD":       "",
		"JWT_SECRET":        "short",
		"JWT_TTL":           "-1h",
		"VAT_RATE":          "10001",
		"TRUSTED_PROXIES":   "nginx",
		"STRIPE_SECRET_KEY": "only-one-of-the-two",
		"ADMIN_EMAIL":       "only-one-of-the-two",
	} {
		t.Run(key, func(t *testing.T) {
			setRequired(t)
			t.Setenv(key, value)
			if _, err := Load(); err == nil {
				t.Errorf("%s=%q was accepted", key, value)
			}
		})
	}
}
