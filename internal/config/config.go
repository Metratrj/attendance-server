// Package config provides application configuration settings loaded from environment variables.
package config

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/caarlos0/env/v9"
	"github.com/joho/godotenv"
)

// Config holds the application's configuration settings.
// These settings are loaded from environment variables and can be
// overridden by a .env file.
type Config struct {
	AppEnv string `env:"APP_ENV" envDefault:"development"` // Application environment (e.g., development, production)
	Port   int    `env:"PORT" envDefault:"50051"`          // Port for the gRPC server to listen on

	DatabaseURL string `env:"DATABASE_URL"`                // PostgreSQL connection string
	LogLevel    string `env:"LOG_LEVEL" envDefault:"info"` // Logging level (debug, info, warn, error)

	JWTSecret                    string `env:"JWT_SECRET"`                                      // Secret key for signing JWTs (session tokens)
	ServerShutdownTimeoutSeconds int    `env:"SERVER_SHUTDOWN_TIMEOUT_SECONDS" envDefault:"10"` // Timeout for graceful server shutdown

	// Database Connection Pool Settings for pgxpool
	DBMaxConns          int           `env:"DB_MAX_CONNS" envDefault:"50"`           // Maximum number of open connections to the database
	DBMinConns          int           `env:"DB_MIN_CONNS" envDefault:"10"`           // Minimum number of open connections to the database
	DBMaxConnLifetime   time.Duration `env:"DB_MAX_CONN_LIFETIME" envDefault:"5m"`   // Maximum duration a connection can be open
	DBMaxConnIdleTime   time.Duration `env:"DB_MAX_CONN_IDLE_TIME" envDefault:"1m"`  // Maximum duration an idle connection will be kept alive
	DBHealthCheckPeriod time.Duration `env:"DB_HEALTH_CHECK_PERIOD" envDefault:"1m"` // Period for checking the health of idle connections
}

// LoadConfig loads configuration from environment variables.
// It first attempts to load from a .env file in the current directory.
// If the .env file is not found, it proceeds to load directly from environment variables.
// Returns a pointer to a Config struct and an error if parsing fails.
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
