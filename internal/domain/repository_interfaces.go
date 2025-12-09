// Package domain provides the core business entities and interfaces for the attendance system.
package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// StudentRepository defines the interface for student data operations.
type StudentRepository interface {
	// FindByID retrieves a student by their unique identifier.
	// Returns ErrNotFound if the student does not exist.
	FindByID(ctx context.Context, id uuid.UUID) (*Student, error)

	// FindByUsername retrieves a student by their username.
	// Returns ErrNotFound if the student does not exist.
	FindByUsername(ctx context.Context, username string) (*Student, error)

	// Save persists a student record.
	// If the student's ID is empty (uuid.Nil), it creates a new record.
	// Otherwise, it updates an existing record.
	Save(ctx context.Context, student *Student) error
}

// AttendanceRepository defines the interface for attendance record operations.
type AttendanceRepository interface {
	// Save persists an attendance record.
	// If the record's ID is empty (uuid.Nil), it creates a new record.
	Save(ctx context.Context, record *AttendanceRecord) error

	// FindLatestByStudentIDForDate finds the most recent attendance record
	// for a specific student on a given date (ignoring time component of date).
	// Returns ErrNotFound if no record is found for the student on that date.
	FindLatestByStudentIDForDate(ctx context.Context, studentID uuid.UUID, date time.Time) (*AttendanceRecord, error)
}

// ConfigRepository defines the interface for configuration data operations.
type ConfigRepository interface {
	// GetLateCutoffForDate retrieves the DailyConfiguration for a specific date.
	// Returns ErrNotFound if no configuration is found for the given date.
	GetLateCutoffForDate(ctx context.Context, date time.Time) (*DailyConfiguration, error)
}
