package handler

import (
	"fmt"
	"github.com/metratrj/attendance-server/pkg/protocol/v1"
	"strings"
)

// ValidateLoginRequest performs basic validation on the LoginRequest fields.
// It checks for non-empty username and password.
func ValidateLoginRequest(req *v1.LoginRequest) error {
	if strings.TrimSpace(req.GetUsername()) == "" {
		return fmt.Errorf("username cannot be empty")
	}
	if strings.TrimSpace(req.GetPassword()) == "" {
		return fmt.Errorf("password cannot be empty")
	}
	// Add other basic validations like max length if necessary
	return nil
}

// TODO: Implement password strength validation and common password check
// This should be done during user registration or password change, not during login.
// Function signature might be: ValidatePasswordStrength(password string) error
