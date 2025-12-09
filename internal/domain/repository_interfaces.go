package domain

import (
	"context"

	"github.com/google/uuid"
)

// StudentRepository defines the interface for student data operations.
type StudentRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) (*Student, error)
	FindByUsername(ctx context.Context, username string) (*Student, error)
	Save(ctx context.Context, student *Student) error
	// For MVP, not exposing all CRUD, just what's needed for login
}

// AttendanceRepository defines the interface for attendance record operations.
type AttendanceRepository interface {
	Save(ctx context.Context, record *AttendanceRecord) error
	FindLatestByStudentIDForDate(ctx context.Context, studentID uuid.UUID, date time.Time) (*AttendanceRecord, error)
	// For MVP, not exposing all CRUD
}

// ConfigRepository defines the interface for configuration data operations.
type ConfigRepository interface {
	GetLateCutoffForDate(ctx context.Context, date time.Time) (*DailyConfiguration, error)
}
