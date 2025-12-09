// Package handler provides gRPC handlers for the attendance service.
package handler

import (
	"context"
	"log/slog"

	"strings"

	"github.com/metratrj/attendance-server/internal/service"
	v1 "github.com/metratrj/attendance-server/pkg/protocol/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GRPCHandler implements the attendancev1.AttendanceServiceServer interface
// and handles incoming gRPC requests.
type GRPCHandler struct {
	v1.UnimplementedAttendanceServiceServer // Embed for forward compatibility, handles unimplemented methods
	authService                             *service.AuthService
	logger                                  *slog.Logger
}

// NewGRPCHandler creates and returns a new GRPCHandler instance.
func NewGRPCHandler(authService *service.AuthService, logger *slog.Logger) *GRPCHandler {
	return &GRPCHandler{
		authService: authService,
		logger:      logger,
	}
}

// Login handles student login and attendance recording.
// It validates the request, calls the AuthService for business logic,
// and returns a LoginResponse with success status and a session token.
func (h *GRPCHandler) Login(ctx context.Context, req *v1.LoginRequest) (*v1.LoginResponse, error) {
	// Validate the request payload
	if err := ValidateLoginRequest(req); err != nil {
		h.logger.Warn("Login attempt with invalid request", "error", err)
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	// Trim whitespace from username to ensure consistent matching
	cleanUsername := strings.TrimSpace(req.GetUsername())

	sessionToken, err := h.authService.Login(ctx, cleanUsername, req.GetPassword())
	if err != nil {
		h.logger.Error("Authentication failed", "error", err)
		// Map internal errors to appropriate gRPC status codes
		// Using error string comparison is brittle; custom error types would be better.
		switch err.Error() {
		case "invalid credentials":
			return nil, status.Error(codes.Unauthenticated, "invalid username or password")
		case "authentication failed", "failed to record attendance", "failed to determine attendance status":
			// These are internal server errors that should not expose details to the client
			return nil, status.Error(codes.Internal, "authentication failed due to server error")
		default:
			// Catch-all for unexpected errors
			return nil, status.Error(codes.Internal, "an unexpected error occurred")
		}
	}

	// Successful login and attendance recording
	return &v1.LoginResponse{
		Success:      true,
		SessionToken: sessionToken,
	}, nil
}
