// Package repository provides database migration functionalities.
package repository

import (
	"fmt"
	"log/slog"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres" // PostgreSQL driver for migrate
	_ "github.com/golang-migrate/migrate/v4/source/file"       // File source for migrations
)

// RunMigrations applies database migrations from the "migrations" directory.
// It uses the provided database URL to connect to the PostgreSQL database.
// If there are no new migrations, it returns migrate.ErrNoChange.
func RunMigrations(dbURL string, logger *slog.Logger) error {
	m, err := migrate.New(
		"file://migrations", // Path to your migration files relative to the executable
		dbURL,
	)
	if err != nil {
		return fmt.Errorf("failed to create migrate instance: %w", err)
	}

	// Apply migrations. If no change, it's not an error.
	if err = m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to apply migrations: %w", err)
	}
	logger.Info("Database migrations applied successfully")
	return nil
}
