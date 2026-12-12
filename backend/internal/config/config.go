package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

// Config agrupa la configuración de ejecución del servidor backend.
type Config struct {
	Port           string
	DatabaseURL    string
	FrontendOrigin string
	JWTSecret      string
	JWTAccessTTL   time.Duration
	JWTRefreshTTL  time.Duration
}

// Load carga las variables de entorno (desde .env si existe) y valida las obligatorias.
func Load() (Config, error) {
	// En desarrollo cargamos .env; en producción las variables suelen venir del entorno.
	_ = godotenv.Load()

	accessTTL, err := getDurationOrDefault("JWT_ACCESS_TTL", 15*time.Minute)
	if err != nil {
		return Config{}, err
	}

	refreshTTL, err := getDurationOrDefault("JWT_REFRESH_TTL", 7*24*time.Hour)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		Port:           getEnvOrDefault("PORT", "3000"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		FrontendOrigin: getEnvOrDefault("FRONTEND_ORIGIN", "http://localhost:5173"),
		JWTSecret:      getEnvOrDefault("JWT_SECRET", "dev-insecure-jwt-secret-change-me"),
		JWTAccessTTL:   accessTTL,
		JWTRefreshTTL:  refreshTTL,
	}

	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}

	return cfg, nil
}

func getEnvOrDefault(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getDurationOrDefault(key string, fallback time.Duration) (time.Duration, error) {
	val := os.Getenv(key)
	if val == "" {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(val)
	if err != nil {
		return 0, fmt.Errorf("invalid duration for %s: %w", key, err)
	}
	return parsed, nil
}
