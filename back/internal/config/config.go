// Package config loads and exposes application configuration from environment
// variables (and an optional .env file), mirroring the parameters used by the
// former Symfony "user" micro-service (APP_ENV, DATABASE_URL, JWT_*, CORS_*, ...).
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/sirupsen/logrus"
)

// Config centralizes every environment-driven setting used by the service.
type Config struct {
	AppEnv  string // dev | prod | test
	AppPort string
	Version string
	AppSecret string
	DatabaseURL string
	CORSAllowOrigin string
	JWTTokenTTL int // seconds
	// JWTPrivateKeyPath / JWTPublicKeyPath / JWTPassphrase configure the RS256
	// keypair used to sign/verify JWTs (same variable names as the former
	// Symfony LexikJWTAuthenticationBundle: JWT_SECRET_KEY, JWT_PUBLIC_KEY,
	// JWT_PASSPHRASE). If the key files do not exist yet, they are generated
	// on first boot.
	JWTPrivateKeyPath string
	JWTPublicKeyPath  string
	JWTPassphrase     string
	LimitMessagesAge string
	GPTAPIURL string
	GPTAPIKey string
	GPTModel string
	GPTTemperature string
	KeysDir string // directory holding the RSA keypair used for client <-> server encryption
	LogLevel string
}

// Load reads the .env file (if present) then builds a Config from the
// environment, applying sane defaults so the service can boot even when a
// variable is missing.
func Load() *Config {
	// Try the local .env first, then fall back to the repository-wide .env
	// (used when this service runs from the monorepo root in docker-compose).
	// for _, candidate := range []string{".env", filepath.Join("..", ".env")} {
	// 	if _, err := os.Stat(candidate); err == nil {
	// 		if err := godotenv.Load(candidate); err != nil {
	// 			logrus.WithError(err).WithField("file", candidate).Warn("Failed to load .env file")
	// 		}
	// 		break
	// 	}
	// }

	cfg := &Config{
		AppEnv:  getEnv("APP_ENV", "dev"),
		AppPort: getEnv("USER_GO_PORT", getEnv("PORT", "8000")),
		Version: getEnv("VERSION", "dev"),

		AppSecret: getEnv("APP_SECRET", "insecure-development-secret-change-me"),

		DatabaseURL: os.Getenv("DATABASE_URL"),

		CORSAllowOrigin: getEnv("CORS_ALLOW_ORIGIN", "^.*$"),

		JWTTokenTTL: getEnvInt("JWT_TOKEN_TTL", 86400),

		JWTPrivateKeyPath: getEnv("JWT_SECRET_KEY", filepath.Join("config", "jwt", "private.pem")),
		JWTPublicKeyPath:  getEnv("JWT_PUBLIC_KEY", filepath.Join("config", "jwt", "public.pem")),
		JWTPassphrase:     os.Getenv("JWT_PASSPHRASE"),

		LimitMessagesAge: getEnv("LIMIT_MESSAGES_AGE", "-1 week"),

		GPTAPIURL: 		os.Getenv("GPT_API_URL"),
		GPTAPIKey: 		os.Getenv("GPT_API_KEY"),
		GPTModel: 		os.Getenv("GPT_MODEL"),
		GPTTemperature: os.Getenv("GPT_TEMPERATURE"),

		KeysDir: getEnv("RSA_KEYS_DIR", filepath.Join("config", "keys")),

		LogLevel: getEnv("LOG_LEVEL", "info"),
	}

	return cfg
}

// IsProd reports whether the application is running in the "prod" environment.
func (c *Config) IsProd() bool {
	return strings.EqualFold(c.AppEnv, "prod")
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	raw, ok := os.LookupEnv(key)
	if !ok || raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		logrus.WithError(err).WithField("key", key).Warn("Invalid integer environment variable, using fallback")
		return fallback
	}
	return value
}

// String renders a safe (secret-free) representation of the config for logs.
func (c *Config) String() string {
	return fmt.Sprintf(
		"AppEnv=%s Port=%s Version=%s LogLevel=%s",
		c.AppEnv, c.AppPort, c.Version, c.LogLevel,
	)
}
