// Package repository provides data access logic for various entities.
package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/metratrj/attendance-server/internal/domain"
)

// ConfigRepo implements domain.ConfigRepository for PostgreSQL.
type ConfigRepo struct {
	db *pgxpool.Pool
}

// NewConfigRepo creates a new ConfigRepo with the given PostgreSQL connection pool.
func NewConfigRepo(db *pgxpool.Pool) *ConfigRepo {
	return &ConfigRepo{db: db}
}

// GetLateCutoffForDate retrieves the DailyConfiguration for a specific date from the database.
// It normalizes the input date to YYYY-MM-DD for comparison with the DATE type in the DB.
// Returns ErrNotFound if no configuration is found for the given date.
func (r *ConfigRepo) GetLateCutoffForDate(ctx context.Context, date time.Time) (*domain.DailyConfiguration, error) {
	config := &domain.DailyConfiguration{}
	// Normalize date to YYYY-MM-DD for accurate comparison with DATE type in DB
	normalizedDate := date.Format("2006-01-02")
	// Combine date and time to create a full timestamp that pgx can scan into time.Time
	query := `SELECT date, date + late_cutoff_time, created_at FROM daily_configurations WHERE date = $1`
	err := r.db.QueryRow(ctx, query, normalizedDate).Scan(
		&config.Date,
		&config.LateCutoffTime,
		&config.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get late cutoff for date %s: %w", normalizedDate, err)
	}
	return config, nil
}
