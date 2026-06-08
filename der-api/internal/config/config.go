package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Auth     AuthConfig
	Redis    RedisConfig
}

type RedisConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DB       int
	Prefix   string
}

// Enabled returns true when a Redis host is configured.
func (r RedisConfig) Enabled() bool { return r.Host != "" }

type ServerConfig struct {
	Port    string
	GinMode string
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type AuthConfig struct {
	APIKey string

	// Keycloak — ใช้เมื่อ migrate จาก static API key ไป JWT verification
	// ดู internal/middleware/auth.go สำหรับ BearerTokenKeycloak() skeleton
	KeycloakURL          string // KEYCLOAK_URL
	KeycloakRealm        string // KEYCLOAK_REALM
	KeycloakClientID     string // KEYCLOAK_CLIENT_ID
	KeycloakClientSecret string // KEYCLOAK_CLIENT_SECRET
}

func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Password, d.DBName, d.SSLMode,
	)
}

func Load() (*Config, error) {
	// Load .env if present (dev only; Docker uses env vars directly)
	_ = godotenv.Load()

	dbPort, _ := strconv.Atoi(getEnv("DB_PORT", "5432"))

	return &Config{
		Server: ServerConfig{
			Port:    getEnv("SERVER_PORT", "8080"),
			GinMode: getEnv("GIN_MODE", "release"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     dbPort,
			User:     getEnv("DB_USER", "der_user"),
			Password: getEnv("DB_PASSWORD", "der_password"),
			DBName:   getEnv("DB_NAME", "der_db"),
			SSLMode:  getEnv("DB_SSL_MODE", "disable"),
		},
		Auth: AuthConfig{
			APIKey:               getEnv("API_KEY", "changeme-api-key"),
			KeycloakURL:          getEnv("KEYCLOAK_URL", ""),
			KeycloakRealm:        getEnv("KEYCLOAK_REALM", ""),
			KeycloakClientID:     getEnv("KEYCLOAK_CLIENT_ID", ""),
			KeycloakClientSecret: getEnv("KEYCLOAK_CLIENT_SECRET", ""),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", ""),
			Port:     getEnvInt("REDIS_PORT", 6379),
			User:     getEnv("REDIS_USER", ""),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
			Prefix:   getEnv("REDIS_PREFIX", "der"),
		},
	}, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
