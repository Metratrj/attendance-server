// Package repository provides data access logic for various entities.
package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/metratrj/attendance-server/internal/domain"
)

// AttendanceRepo implements domain.AttendanceRepository for PostgreSQL.
type AttendanceRepo struct {
	db *pgxpool.Pool
}

// NewAttendanceRepo creates a new AttendanceRepo with the given PostgreSQL connection pool.
func NewAttendanceRepo(db *pgxpool.Pool) *AttendanceRepo {
	return &AttendanceRepo{db: db}
}

// Save persists an attendance record to the database.
// If the record's ID is empty (uuid.Nil), it generates a new UUID and sets the creation timestamp.
func (r *AttendanceRepo) Save(ctx context.Context, record *domain.AttendanceRecord) error {
	if record.ID == uuid.Nil {
		record.ID = uuid.New()
		record.CreatedAt = time.Now()
	}
	query := `INSERT INTO attendance_records (id, student_id, login_time, status, is_relogin, session_token, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := r.db.Exec(ctx, query, record.ID, record.StudentID, record.LoginTime, record.Status, record.IsReLogin, record.SessionToken, record.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to insert attendance record: %w", err)
	}
	return nil
}

// FindLatestByStudentIDForDate finds the latest attendance record for a student on a given date.
// The `date` parameter should typically be the start of the day (e.g., YYYY-MM-DD 00:00:00 UTC)
// and the query will consider records within that entire day.
// Returns ErrNotFound if no record is found for the student on that date.
func (r *AttendanceRepo) FindLatestByStudentIDForDate(ctx context.Context, studentID uuid.UUID, date time.Time) (*domain.AttendanceRecord, error) {
	record := &domain.AttendanceRecord{}
	// Query for records within the specified date range (start of day to end of day)
	// Ordered by login_time DESC to get the latest.
	query := `
		SELECT id, student_id, login_time, status, is_relogin, session_token, created_at
		FROM attendance_records
		WHERE student_id = $1 AND login_time >= $2 AND login_time < $2 + interval '1 day'
		ORDER BY login_time DESC
		LIMIT 1
	`
	err := r.db.QueryRow(ctx, query, studentID, date).Scan(
		&record.ID,
		&record.StudentID,
		&record.LoginTime,
		&record.Status,
		&record.IsReLogin,
		&record.SessionToken,
		&record.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to find latest attendance record: %w", err)
	}
	return record, nil
}
