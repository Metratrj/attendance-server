// Package domain provides the core business entities and interfaces for the attendance system.
package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Student represents a student authorized to log in.
type Student struct {
	ID           uuid.UUID
	Username     string
	PasswordHash string // Stored Argon2id hash (includes salt and parameters)
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// AttendanceStatus defines the status of an attendance record.
type AttendanceStatus string

const (
	StatusPresent AttendanceStatus = "PRESENT" // Student logged in before the cutoff time.
	StatusLate    AttendanceStatus = "LATE"    // Student logged in after the cutoff time.
)

// ErrNotFound is returned when a requested entity is not found in the repository.
var ErrNotFound = fmt.Errorf("entity not found")

// AttendanceRecord represents a single login event.
type AttendanceRecord struct {
	ID           uuid.UUID
	StudentID    uuid.UUID
	LoginTime    time.Time
	Status       AttendanceStatus // Whether the student was Present or Late.
	IsReLogin    bool             // True if this is a subsequent login for the same student on the same day.
	SessionToken string           // The session token issued upon successful login, for audit correlation.
	CreatedAt    time.Time
}

// DailyConfiguration holds rules for a specific date, e.g., the late cutoff time.
type DailyConfiguration struct {
	Date           time.Time // The specific date this configuration applies to (YYYY-MM-DD).
	LateCutoffTime time.Time // The time of day after which logins are marked as "Late".
	CreatedAt      time.Time
}
