package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/metratrj/attendance-server/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AttendanceRepo implements domain.AttendanceRepository for PostgreSQL.
type AttendanceRepo struct {
	db *pgxpool.Pool
}

// NewAttendanceRepo creates a new AttendanceRepo.
func NewAttendanceRepo(db *pgxpool.Pool) *AttendanceRepo {
	return &AttendanceRepo{db: db}
}

// Save saves an attendance record.
func (r *AttendanceRepo) Save(ctx context.Context, record *domain.AttendanceRecord) error {
	// TODO: Implement actual database insert
	return fmt.Errorf("not implemented")
}

// FindLatestByStudentIDForDate finds the latest attendance record for a student on a given date.
func (r *AttendanceRepo) FindLatestByStudentIDForDate(ctx context.Context, studentID uuid.UUID, date time.Time) (*domain.AttendanceRecord, error) {
	// TODO: Implement actual database query
	return nil, fmt.Errorf("not implemented")
}
