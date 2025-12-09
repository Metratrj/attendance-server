package repository

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/metratrj/attendance-server/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresDB represents the PostgreSQL database connection pool.
type PostgresDB struct {
	Pool *pgxpool.Pool
	log  *slog.Logger
}

// NewPostgresPool initializes and returns a new PostgreSQL connection pool.
// It assumes migrations have already been run.
func NewPostgresPool(ctx context.Context, cfg *config.Config, logger *slog.Logger) (*PostgresDB, error) {
	poolConfig, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database URL: %w", err)
	}

	poolConfig.MaxConns = int32(cfg.DBMaxConns)
	poolConfig.MinConns = int32(cfg.DBMinConns)
	poolConfig.MaxConnLifetime = cfg.DBMaxConnLifetime
	poolConfig.MaxConnIdleTime = cfg.DBMaxConnIdleTime
	poolConfig.HealthCheckPeriod = cfg.DBHealthCheckPeriod

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Ping the database to verify the connection
	if err = pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to connect to the database: %w", err)
	}

	logger.Info("PostgreSQL connection pool established successfully",
		"max_conns", cfg.DBMaxConns,
		"min_conns", cfg.DBMinConns,
		"max_conn_lifetime", cfg.DBMaxConnLifetime,
		"max_conn_idle_time", cfg.DBMaxConnIdleTime)

	return &PostgresDB{Pool: pool, log: logger}, nil
}

// Close closes the database connection pool.
func (p *PostgresDB) Close() {
	if p.Pool != nil {
		p.Pool.Close()
		p.log.Info("PostgreSQL connection pool closed")
	}
}