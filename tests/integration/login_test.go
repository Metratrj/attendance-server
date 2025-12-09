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
// It also assumes that `TestMain` from repository_test.go has created a test DB.
func TestLoginRPC_Integration(t *testing.T) {
	// Establish a connection to the gRPC server
	conn, err := grpc.Dial(grpcServerAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("Failed to connect to gRPC server at %s: %v. Please ensure the server is running.", grpcServerAddress, err)
	}
	defer conn.Close()

	client := attendancev1.NewAttendanceServiceClient(conn)
	
	// Ensure a test user exists for these tests
	// In a real scenario, this would involve a test setup utility to provision users
	// For now, assume "testuser" with "SecurePassword123!" already exists in the test DB
	// created by a setup script or manual insertion.

	// Test Case 1: Valid credentials (expect success)
	t.Run("ValidCredentials", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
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
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		req := &attendancev1.LoginRequest{
			Username: "testuser",
			Password: "WrongPassword!",
		}
		resp, err := client.Login(ctx, req)
		if err == nil {
			t.Fatalf("Login RPC unexpectedly succeeded with invalid credentials. Response: %+v", resp)
		}
		fmt.Printf("Login failed as expected for invalid credentials: %v\n", err)
	})

	// Test Case 3: Empty credentials (expect failure)
	t.Run("EmptyCredentials", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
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

	// Test Case 4: Duplicate Login (expect success, IsReLogin flag checked in DB)
	// This test relies on directly inspecting the DB, which is fine for integration tests.
	t.Run("DuplicateLogin", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		// First login
		req := &attendancev1.LoginRequest{
			Username: "testuser",
			Password: "SecurePassword123!",
		}
		_, err := client.Login(ctx, req)
		if err != nil {
			t.Fatalf("First login failed in duplicate test: %v", err)
		}

		// Second login shortly after
		resp, err := client.Login(ctx, req)
		if err != nil {
			t.Fatalf("Second login failed in duplicate test: %v", err)
		}
		if !resp.GetSuccess() {
			t.Errorf("Second login with valid credentials unexpectedly failed. Response: %+v", resp)
		}
		
		// To truly validate IsReLogin, we'd query the DB directly,
		// but since the gRPC response doesn't contain it, we can't assert it here.
		// The `repository_test.go` will test the `FindLatestByStudentIDForDate` to ensure correct `IsReLogin` logic.
		// This test focuses on the client-facing RPC behavior.
		fmt.Println("Duplicate login attempt handled by server.")
	})
}