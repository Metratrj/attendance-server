package repository

import (
	"database/sql"
	"fmt"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres" // PostgreSQL driver for migrate
	_ "github.com/golang-migrate/migrate/v4/source/file"     // File source for migrations
	"log/slog"
	"time"
)

// NewPostgresDB creates a new PostgreSQL database connection pool.
// It also ensures that database migrations are applied.
func NewPostgresDB(dbURL string, logger *slog.Logger) (*sql.DB, error) {
	// Initialize the migration engine
	m, err := migrate.New(
		"file://migrations", // Path to your migration files
		dbURL,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create migrate instance: %w", err)
	}

	// Apply migrations
	if err = m.Up(); err != nil && err != migrate.ErrNoChange {
		return nil, fmt.Errorf("failed to apply migrations: %w", err)
	}
	logger.Info("Database migrations applied successfully")

	// Open a standard database connection for the application
	db, err := sql.Open("pgx", dbURL) // Use "pgx" driver name for database/sql
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Ping the database to verify the connection
	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to connect to the database: %w", err)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(25)                 // Max number of open connections
	db.SetMaxIdleConns(25)                 // Max number of idle connections
	db.SetConnMaxLifetime(5 * time.Minute) // Max connection lifetime

	logger.Info("Database connection pool established")
	return db, nil
}
