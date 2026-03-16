package config

import (
	"os"
)

// Config описывает все настройки приложения.
type Config struct {
	HTTPPort string

	DatabaseURL string

	JWTSecret       string
	JWTAccessTTLMin int

	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	SMTPFrom     string

	IMAPHost string
	IMAPPort int

	// Для упрощённой поддержки Google OAuth (заглушка / базовые поля).
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string
}

// Load загружает конфигурацию из переменных окружения.
func Load() (*Config, error) {
	cfg := &Config{
		HTTPPort:          getenv("HTTP_PORT", "8080"),
		DatabaseURL:       getenv("DATABASE_URL", "postgres://user:password@localhost:5432/subscriptions?sslmode=disable"),
		JWTSecret:         getenv("JWT_SECRET", "supersecret"),
		JWTAccessTTLMin:   60,
		SMTPHost:          getenv("SMTP_HOST", "smtp.example.com"),
		SMTPPort:          587,
		SMTPUsername:      getenv("SMTP_USERNAME", "no-reply@example.com"),
		SMTPPassword:      getenv("SMTP_PASSWORD", "password"),
		SMTPFrom:          getenv("SMTP_FROM", "no-reply@example.com"),
		IMAPHost:          getenv("IMAP_HOST", "imap.example.com"),
		IMAPPort:          993,
		GoogleClientID:    getenv("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret: getenv("GOOGLE_CLIENT_SECRET", ""),
		GoogleRedirectURL: getenv("GOOGLE_REDIRECT_URL", ""),
	}

	return cfg, nil
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

