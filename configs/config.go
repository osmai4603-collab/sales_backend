package configs

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	DatabaseURL       string
	IntegrationURL    string
	Addr              string
	JWTSecret         string
	JWTIssuer         string
	JWTAudience       string
	JWTTTL            time.Duration
	WebhookSecret     string
	DrainDelay        time.Duration
	ShutdownTimeout   time.Duration
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
}

func Load() (Config, error) {
	cfg := Config{
		DatabaseURL:       envOr("DATABASE_URL", ""),
		IntegrationURL:    envOr("ACCOUNTANT_INTEGRATION_URL", ""),
		Addr:              envOr("HTTP_ADDR", ":8080"),
		JWTSecret:         envOr("JWT_SECRET", ""),
		JWTIssuer:         envOr("JWT_ISSUER", ""),
		JWTAudience:       envOr("JWT_AUDIENCE", ""),
		JWTTTL:            durationOr("JWT_TTL", 24*time.Hour),
		WebhookSecret:     envOr("WEBHOOK_SECRET", ""),
		DrainDelay:        durationOr("SERVER_DRAIN_DELAY", 5*time.Second),
		ShutdownTimeout:   durationOr("SERVER_SHUTDOWN_TIMEOUT", 30*time.Second),
		ReadHeaderTimeout: durationOr("SERVER_READ_HEADER_TIMEOUT", 5*time.Second),
		ReadTimeout:       durationOr("SERVER_READ_TIMEOUT", 30*time.Second),
		WriteTimeout:      durationOr("SERVER_WRITE_TIMEOUT", 30*time.Second),
		IdleTimeout:       durationOr("SERVER_IDLE_TIMEOUT", 60*time.Second),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.JWTSecret == "" {
		return Config{}, fmt.Errorf("JWT_SECRET is required")
	}
	// WEBHOOK_SECRET is optional until a webhook endpoint is wired. When a
	// webhook route is added it must validate signatures using this secret.
	return cfg, nil
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func durationOr(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err == nil {
		return parsed
	}
	return fallback
}
