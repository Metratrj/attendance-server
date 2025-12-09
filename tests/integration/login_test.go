package integration_test

import (
	"context"
	"fmt"
	"github.com/metratrj/attendance-server/pkg/protocol/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"testing"
	"time"
)

const (
	grpcServerAddress = "localhost:50051" // Should be configurable
)

// TestLoginRPC_Integration verifies the Login RPC call to a running server.
// This test expects a gRPC server to be running at grpcServerAddress.
func TestLoginRPC_Integration(t *testing.T) {
	// Establish a connection to the gRPC server
	conn, err := grpc.Dial(grpcServerAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("Failed to connect to gRPC server at %s: %v. Please ensure the server is running.", grpcServerAddress, err)
	}
	defer conn.Close()

	client := attendancev1.NewAttendanceServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Test Case 1: Valid credentials (expect success)
	// NOTE: This requires a pre-existing user in the database for the test.
	// User creation for testing should be part of a setup script or test helper.
	t.Run("ValidCredentials", func(t *testing.T) {
		req := &attendancev1.LoginRequest{
			Username: "testuser",
			Password: "SecurePassword123!",
		}
		resp, err := client.Login(ctx, req)
		if err != nil {
			t.Fatalf("Login RPC failed with valid credentials: %v", err)
		}
		if !resp.GetSuccess() {
			t.Errorf("Login with valid credentials unexpectedly failed. Response: %+v", resp)
		}
		if resp.GetSessionToken() == "" {
			t.Errorf("Login with valid credentials returned empty session token")
		}
		fmt.Printf("Login success with token: %s\n", resp.GetSessionToken())
	})

	// Test Case 2: Invalid credentials (expect failure)
	t.Run("InvalidCredentials", func(t *testing.T) {
		req := &attendancev1.LoginRequest{
			Username: "testuser",
			Password: "WrongPassword!",
		}
		resp, err := client.Login(ctx, req)
		if err == nil {
			t.Fatalf("Login RPC unexpectedly succeeded with invalid credentials. Response: %+v", resp)
		}
		// Expecting a gRPC status error, e.g., codes.Unauthenticated
		// For now, just check if err is not nil. Specific error handling comes later.
		fmt.Printf("Login failed as expected for invalid credentials: %v\n", err)
	})

	// Test Case 3: Empty credentials (expect failure)
	t.Run("EmptyCredentials", func(t *testing.T) {
		req := &attendancev1.LoginRequest{
			Username: "",
			Password: "",
		}
		resp, err := client.Login(ctx, req)
		if err == nil {
			t.Fatalf("Login RPC unexpectedly succeeded with empty credentials. Response: %+v", resp)
		}
		fmt.Printf("Login failed as expected for empty credentials: %v\n", err)
	})
}
