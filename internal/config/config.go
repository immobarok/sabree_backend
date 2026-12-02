package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"

	"sabree/pkg/utils"
)

type Config struct {
	AppName            string
	AppEnv             string
	AppPort            string
	GinMode            string
	PostgresDSN        string
	JWTSecret          string
	JWTAccessTTL       time.Duration
	JWTRefreshTTL      time.Duration
	ResendAPIKey           string
	MailFrom               string
	FrontendURL            string
	CORSAllowedOrigins     []string
	StorageEndpoint        string
	StorageRegion          string
	StorageBucket          string
	StorageAccessKeyID     string
	StorageSecretAccessKey string
	InboundWebhookSecret   string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		AppName:                utils.GetEnv("APP_NAME", "sabree"),
		AppEnv:                 utils.GetEnv("APP_ENV", "development"),
		AppPort:                utils.GetEnv("APP_PORT", "8080"),
		GinMode:                utils.GetEnv("GIN_MODE", "debug"),
		PostgresDSN:            os.Getenv("POSTGRES_DSN"),
		JWTSecret:              os.Getenv("JWT_SECRET"),
		JWTAccessTTL:           utils.GetEnvDuration("JWT_ACCESS_TTL", 15*time.Minute),
		JWTRefreshTTL:          utils.GetEnvDuration("JWT_REFRESH_TTL", 168*time.Hour),
		ResendAPIKey:           os.Getenv("RESEND_API_KEY"),
		MailFrom:               utils.GetEnv("MAIL_FROM", "SABRE <noreply@example.com>"),
		FrontendURL:            strings.TrimRight(utils.GetEnv("FRONTEND_URL", "http://localhost:3000"), "/"),
		CORSAllowedOrigins:     utils.GetEnvSlice("CORS_ALLOWED_ORIGINS", []string{"http://localhost:3000"}),
		StorageEndpoint:        strings.TrimRight(os.Getenv("STORAGE_ENDPOINT"), "/"),
		StorageRegion:          utils.GetEnv("STORAGE_REGION", "auto"),
		StorageBucket:          os.Getenv("STORAGE_BUCKET"),
		StorageAccessKeyID:     os.Getenv("STORAGE_ACCESS_KEY_ID"),
		StorageSecretAccessKey: os.Getenv("STORAGE_SECRET_ACCESS_KEY"),
		InboundWebhookSecret:   os.Getenv("INBOUND_WEBHOOK_SECRET"),
	}

	if cfg.PostgresDSN == "" {
		return nil, fmt.Errorf("POSTGRES_DSN is required")
	}

	return cfg, nil
}

func (c *Config) Addr() string {
	return ":" + c.AppPort
}
