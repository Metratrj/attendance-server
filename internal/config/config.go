package config

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/caarlos0/env/v9"
	"github.com/joho/godotenv"
)

// Config holds the application's configuration settings.
type Config struct {
	AppEnv         string `env:"APP_ENV" envDefault:"development"`
	Port           int    `env:"PORT" envDefault:"50051"`
	DatabaseURL    string `env:"DATABASE_URL,secret"`
	LogLevel       string `env:"LOG_LEVEL" envDefault:"info"`
	JWTSecret      string `env:"JWT_SECRET,secret"` // For session tokens
	ServerShutdownTimeoutSeconds int `env:"SERVER_SHUTDOWN_TIMEOUT_SECONDS" envDefault:"10"`
}

// LoadConfig loads configuration from environment variables.
// It first attempts to load from a .env file if it exists.
func LoadConfig(logger *slog.Logger) (*Config, error) {
	// Try to load .env file, but don't fail if it doesn't exist
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		logger.Warn("Could not load .env file", slog.String("error", err.Error()))
	} else if err == nil {
		logger.Info(".env file loaded successfully")
	}


	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("failed to parse environment variables: %w", err)
	}
	return cfg, nil
}
