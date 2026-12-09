package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config agrupa la configuración de ejecución del servidor backend.
type Config struct {
	Port           string
	DatabaseURL    string
	FrontendOrigin string
}

// Load carga las variables de entorno (desde .env si existe) y valida las obligatorias.
func Load() (Config, error) {
	// En desarrollo cargamos .env; en producción las variables suelen venir del entorno.
	_ = godotenv.Load()

	cfg := Config{
		Port:           getEnvOrDefault("PORT", "3000"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		FrontendOrigin: getEnvOrDefault("FRONTEND_ORIGIN", "http://localhost:5173"),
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
