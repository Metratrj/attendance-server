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
	jwtSecret      string // From config, for token generation
}

// NewAuthService creates a new AuthService.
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
		jwtSecret:      jwtSecret, // TODO: Implement actual JWT token generation
	}
}

// Login performs student authentication and records attendance.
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
	today := time.Now().UTC().Truncate(24 * time.Hour) // Truncate to start of day for comparison
	var isReLogin bool
	var attendanceStatus domain.AttendanceStatus

	// Check for existing login today to determine isReLogin flag
	latestRecord, err := s.attendanceRepo.FindLatestByStudentIDForDate(ctx, student.ID, today)
	if err != nil && err != domain.ErrNotFound {
		s.logger.Error("Failed to find latest attendance record for student", "error", err, "student_id", student.ID)
		return "", fmt.Errorf("failed to record attendance")
	}
	if latestRecord != nil {
		isReLogin = true
	}

	// Determine attendance status (Present vs. Late)
	config, err := s.configRepo.GetLateCutoffForDate(ctx, today)
	if err != nil {
		if err == domain.ErrNotFound {
			// No specific config for today, default to always present or a global default
			s.logger.Warn("No daily configuration found for today, defaulting to Present status", "date", today)
			attendanceStatus = domain.StatusPresent
		} else {
			s.logger.Error("Failed to get daily configuration", "error", err, "date", today)
			return "", fmt.Errorf("failed to determine attendance status")
		}
	} else {
		// Compare current login time with the cutoff time for today
		loginTime := time.Now().UTC()
		cutoffTime := config.LateCutoffTime // This will be a time.Time, extract only time part.
		// For accurate comparison, create a time.Time object for cutoff today
		todayCutoff := time.Date(loginTime.Year(), loginTime.Month(), loginTime.Day(),
			cutoffTime.Hour(), cutoffTime.Minute(), cutoffTime.Second(), cutoffTime.Nanosecond(), loginTime.Location())

		if loginTime.After(todayCutoff) {
			attendanceStatus = domain.StatusLate
		} else {
			attendanceStatus = domain.StatusPresent
		}
	}

	// 4. Save attendance record
	// TODO: Replace with actual JWT token generation if needed, or a simple opaque token
	sessionToken := uuid.New().String() // Placeholder for actual JWT/session token
	record := &domain.AttendanceRecord{
		StudentID:    student.ID,
		LoginTime:    time.Now().UTC(),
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
