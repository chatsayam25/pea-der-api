package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Server    ServerConfig
	DERApi    DERApiConfig
	Simulator SimConfig
}

type ServerConfig struct {
	Port string
}

type DERApiConfig struct {
	BaseURL     string
	APIKey      string
	BearerToken string // Authorization: Bearer <token> (optional; empty = no auth header)
}

type SimConfig struct {
	TickInterval    time.Duration // how often each device sends MMXU
	MSQIEvery       int           // send MSQI every N ticks
	MHANEvery       int           // send MHAN every N ticks
	EnergyEvery     int           // send Energy every N ticks
	MaxWorkers      int
}

func Load() *Config {
	_ = godotenv.Load()

	tickMs, _ := strconv.Atoi(getEnv("TICK_MS", "3000"))
	msqiEvery, _ := strconv.Atoi(getEnv("MSQI_EVERY", "5"))
	mhanEvery, _ := strconv.Atoi(getEnv("MHAN_EVERY", "10"))
	energyEvery, _ := strconv.Atoi(getEnv("ENERGY_EVERY", "60"))
	workers, _ := strconv.Atoi(getEnv("MAX_WORKERS", "4"))

	return &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "9090"),
		},
		DERApi: DERApiConfig{
			BaseURL:     getEnv("DER_API_URL", "http://der-api:8080"),
			APIKey:      getEnv("DER_API_KEY", "changeme-api-key"),
			BearerToken: getEnv("DER_API_TOKEN", "sim-token"),
		},
		Simulator: SimConfig{
			TickInterval: time.Duration(tickMs) * time.Millisecond,
			MSQIEvery:    msqiEvery,
			MHANEvery:    mhanEvery,
			EnergyEvery:  energyEvery,
			MaxWorkers:   workers,
		},
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
