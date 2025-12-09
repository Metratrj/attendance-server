// Package handler provides gRPC handlers for the attendance service.
package handler

import (
	"fmt"
	"strings"

	v1 "github.com/metratrj/attendance-server/pkg/protocol/v1"
	// For password complexity check, you might integrate a library like 'go-password-validator'
	// For common password check, you'd need a dictionary or service.
)

// ValidateLoginRequest performs basic validation on the LoginRequest fields.
// It checks for non-empty username and password.
// This is for login requests only; password strength validation should occur during registration/update.
func ValidateLoginRequest(req *v1.LoginRequest) error {
	if strings.TrimSpace(req.GetUsername()) == "" {
		return fmt.Errorf("username cannot be empty")
	}
	if strings.TrimSpace(req.GetPassword()) == "" {
		return fmt.Errorf("password cannot be empty")
	}
	// TODO: Add other basic validations like max length for username/password
	// Example: if len(req.GetUsername()) > 50 { return fmt.Errorf("username too long") }
	return nil
}

// TODO: Implement password strength validation and common password check.
// This should be done during user registration or password change, not during login.
// Function signature might be: ValidatePasswordStrength(password string) error
// This would involve checks for:
// - Minimum length
// - Combination of uppercase, lowercase, numbers, special characters
// - Dictionary attacks / common passwords
