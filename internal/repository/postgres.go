// Package repository provides data access logic for various entities.
package repository

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/metratrj/attendance-server/internal/config"
)

// PostgresDB represents the PostgreSQL database connection pool.
type PostgresDB struct {
	Pool *pgxpool.Pool // The underlying pgxpool.Pool instance.
	Log  *slog.Logger  // Logger for database-related operations.
}

// NewPostgresPool initializes and returns a new PostgreSQL connection pool using pgxpool.
// It configures the pool based on the provided Config settings.
// This function assumes that database migrations have already been run.
func NewPostgresPool(ctx context.Context, cfg *config.Config, logger *slog.Logger) (*PostgresDB, error) {
	// Parse the database URL into a pgxpool config struct
	poolConfig, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database URL: %w", err)
	}

	// Apply connection pool settings from configuration
	poolConfig.MaxConns = int32(cfg.DBMaxConns)
	poolConfig.MinConns = int32(cfg.DBMinConns)
	poolConfig.MaxConnLifetime = cfg.DBMaxConnLifetime
	poolConfig.MaxConnIdleTime = cfg.DBMaxConnIdleTime
	poolConfig.HealthCheckPeriod = cfg.DBHealthCheckPeriod

	// Create the connection pool
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Ping the database to verify that the connection is working
	if err = pool.Ping(ctx); err != nil {
		pool.Close() // Close the pool if ping fails
		return nil, fmt.Errorf("failed to connect to the database: %w", err)
	}

	logger.Info("PostgreSQL connection pool established successfully",
		"max_conns", cfg.DBMaxConns,
		"min_conns", cfg.DBMinConns,
		"max_conn_lifetime", cfg.DBMaxConnLifetime,
		"max_conn_idle_time", cfg.DBMaxConnIdleTime)

	return &PostgresDB{Pool: pool, Log: logger}, nil
}

// Close closes the database connection pool.
// It should be called when the application is shutting down.
func (p *PostgresDB) Close() {
	if p.Pool != nil {
		p.Pool.Close()
		p.Log.Info("PostgreSQL connection pool closed")
	}
}
