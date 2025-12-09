// Package service contains the business logic for the attendance system.
package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/metratrj/attendance-server/internal/domain"
	"github.com/metratrj/attendance-server/pkg/util"
	"github.com/google/uuid"
)

// AuthService provides authentication and attendance-related business logic.
type AuthService struct {
	studentRepo    domain.StudentRepository
	attendanceRepo domain.AttendanceRepository
	configRepo     domain.ConfigRepository
	logger         *slog.Logger
	jwtSecret      string // Used for generating session tokens (e.g., JWT)
}

// NewAuthService creates a new AuthService instance with the given repositories, logger, and JWT secret.
func NewAuthService(
	studentRepo domain.StudentRepository,
	attendanceRepo domain.AttendanceRepository,
	configRepo domain.ConfigRepository,
	logger *slog.Logger,
	jwtSecret string,
) *AuthService {
	return &AuthService{
		studentRepo:    studentRepo,
		attendanceRepo: attendanceRepo,
		configRepo:     configRepo,
		logger:         logger,
		jwtSecret:      jwtSecret, // TODO: Implement actual JWT token generation using this secret
	}
}

// Login performs student authentication and records attendance.
// It returns a session token on successful login, or an error if authentication fails
// or attendance cannot be recorded.
func (s *AuthService) Login(ctx context.Context, username, password string) (string, error) {
	// 1. Find student by username
	student, err := s.studentRepo.FindByUsername(ctx, username)
	if err != nil {
		if err == domain.ErrNotFound {
			s.logger.Warn("Login attempt with unknown username", "username", username)
			return "", fmt.Errorf("invalid credentials")
		}
		s.logger.Error("Failed to find student by username", "error", err, "username", username)
		return "", fmt.Errorf("authentication failed")
	}

	// 2. Compare password hash
	match, err := util.ComparePasswordAndHash(password, student.PasswordHash)
	if err != nil {
		s.logger.Error("Error comparing password hash", "error", err, "username", username)
		return "", fmt.Errorf("authentication failed")
	}
	if !match {
		s.logger.Warn("Login attempt with incorrect password", "username", username)
		return "", fmt.Errorf("invalid credentials")
	}

	// 3. Authentication successful, now record attendance
	loginTimeUTC := time.Now().UTC()
	todayUTC := loginTimeUTC.Truncate(24 * time.Hour) // Truncate to start of day for comparison

	var isReLogin bool
	var attendanceStatus domain.AttendanceStatus

	// Check for existing login today to determine isReLogin flag
	latestRecord, err := s.attendanceRepo.FindLatestByStudentIDForDate(ctx, student.ID, todayUTC)
	if err != nil && err != domain.ErrNotFound {
		s.logger.Error("Failed to find latest attendance record for student", "error", err, "student_id", student.ID)
		return "", fmt.Errorf("failed to record attendance")
	}
	if latestRecord != nil {
		isReLogin = true
	}

	// Determine attendance status (Present vs. Late)
	config, err := s.configRepo.GetLateCutoffForDate(ctx, todayUTC)
	if err != nil {
		if err == domain.ErrNotFound {
			// No specific config for today, default to always present
			s.logger.Warn("No daily configuration found for today, defaulting to Present status", "date", todayUTC.Format("2006-01-02"))
			attendanceStatus = domain.StatusPresent
		} else {
			s.logger.Error("Failed to get daily configuration", "error", err, "date", todayUTC.Format("2006-01-02"))
			return "", fmt.Errorf("failed to determine attendance status")
		}
	} else {
		// Compare current login time with the cutoff time for today
		cutoffTime := config.LateCutoffTime // This is just a time.Time, need to combine with today's date
		todayCutoff := time.Date(
			loginTimeUTC.Year(), loginTimeUTC.Month(), loginTimeUTC.Day(),
			cutoffTime.Hour(), cutoffTime.Minute(), cutoffTime.Second(), cutoffTime.Nanosecond(),
			loginTimeUTC.Location(),
		)

		if loginTimeUTC.After(todayCutoff) {
			attendanceStatus = domain.StatusLate
		} else {
			attendanceStatus = domain.StatusPresent
		}
	}

	// 4. Save attendance record
	// Generate a new UUID for the session token for audit purposes, or use a proper JWT.
	sessionToken := uuid.New().String() 
	record := &domain.AttendanceRecord{
		StudentID:    student.ID,
		LoginTime:    loginTimeUTC,
		Status:       attendanceStatus,
		IsReLogin:    isReLogin,
		SessionToken: sessionToken,
	}

	if err := s.attendanceRepo.Save(ctx, record); err != nil {
		s.logger.Error("Failed to save attendance record", "error", err, "student_id", student.ID)
		return "", fmt.Errorf("failed to record attendance")
	}

	s.logger.Info("Student logged in successfully",
		"username", username,
		"student_id", student.ID,
		"status", attendanceStatus,
		"is_relogin", isReLogin)

	return sessionToken, nil
}