package handler

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/metratrj/attendance-server/internal/service"
	"github.com/metratrj/attendance-server/pkg/protocol/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GRPCHandler implements the attendancev1.AttendanceServiceServer interface.
type GRPCHandler struct {
	v1.UnimplementedAttendanceServiceServer // Embed for forward compatibility
	authService                             *service.AuthService
	logger                                  *slog.Logger
}

// NewGRPCHandler creates a new GRPCHandler.
func NewGRPCHandler(authService *service.AuthService, logger *slog.Logger) *GRPCHandler {
	return &GRPCHandler{
		authService: authService,
		logger:      logger,
	}
}

// Login handles student login and attendance recording.
func (h *GRPCHandler) Login(ctx context.Context, req *v1.LoginRequest) (*v1.LoginResponse, error) {
	// Validate the request payload
	if err := ValidateLoginRequest(req); err != nil {
		h.logger.Warn("Login attempt with invalid request", "error", err)
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	sessionToken, err := h.authService.Login(ctx, req.GetUsername(), req.GetPassword())
	if err != nil {
		h.logger.Error("Authentication failed", "error", err)
		// Map internal errors to appropriate gRPC status codes
		switch err.Error() { // A bit brittle, better to use custom error types
		case "invalid credentials":
			return nil, status.Error(codes.Unauthenticated, "invalid username or password")
		case "authentication failed", "failed to record attendance", "failed to determine attendance status":
			return nil, status.Error(codes.Internal, "authentication failed due to server error")
		default:
			return nil, status.Error(codes.Internal, "an unexpected error occurred")
		}
	}

	return &v1.LoginResponse{
		Success:      true,
		SessionToken: sessionToken,
	}, nil
}
