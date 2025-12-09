package domain

import (
	"time"

	"github.com/google/uuid"
)

// Student represents a student authorized to log in.
type Student struct {
	ID           uuid.UUID
	Username     string
	PasswordHash string // Stored hash (includes salt and params)
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// AttendanceStatus defines the status of an attendance record.
type AttendanceStatus string

const (
	StatusPresent AttendanceStatus = "PRESENT"
	StatusLate    AttendanceStatus = "LATE"
)

// ErrNotFound is returned when a requested entity is not found.
var ErrNotFound = fmt.Errorf("entity not found")

// AttendanceRecord represents a single login event.
type AttendanceRecord struct {
	ID          uuid.UUID
	StudentID   uuid.UUID
	LoginTime   time.Time
	Status      AttendanceStatus
	IsReLogin   bool // True if student already logged in today
	SessionToken string // Token used for audit correlation (or actual session token)
	CreatedAt   time.Time
}

// DailyConfiguration holds rules for a specific date, e.g., late cutoff time.
type DailyConfiguration struct {
	Date         time.Time
	LateCutoffTime time.Time // Only time part is relevant for comparison
	CreatedAt    time.Time
}
