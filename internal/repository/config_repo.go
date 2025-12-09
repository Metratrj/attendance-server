package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/metratrj/attendance-server/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ConfigRepo implements domain.ConfigRepository for PostgreSQL.
type ConfigRepo struct {
	db *pgxpool.Pool
}

// NewConfigRepo creates a new ConfigRepo.
func NewConfigRepo(db *pgxpool.Pool) *ConfigRepo {
	return &ConfigRepo{db: db}
}

// GetLateCutoffForDate retrieves the DailyConfiguration for a specific date.
func (r *ConfigRepo) GetLateCutoffForDate(ctx context.Context, date time.Time) (*domain.DailyConfiguration, error) {
	config := &domain.DailyConfiguration{}
	// Normalize date to YYYY-MM-DD for accurate comparison with DATE type in DB
	normalizedDate := date.Format("2006-01-02")
	query := `SELECT date, late_cutoff_time, created_at FROM daily_configurations WHERE date = $1`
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