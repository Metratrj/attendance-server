package load_test

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/metratrj/attendance-server/pkg/protocol/v1"
	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	grpcServerAddress = "localhost:50051" // Should match actual server address
	numUsers          = 100               // Number of simulated concurrent users
	requestsPerUser   = 10                // Number of login requests each user makes
)

// TestConcurrentLogin simulates concurrent login requests.
// This test requires the gRPC server to be running and a test user (e.g., "testuser", "SecurePassword123!")
// to exist in the database.
func TestConcurrentLogin(t *testing.T) {
	// Establish a single connection for all users to simulate client behavior
	// In a real load test, you might open multiple connections or pool them
	conn, err := grpc.Dial(grpcServerAddress, grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(), // Block until connection is established
		grpc.WithTimeout(5*time.Second))
	if err != nil {
		t.Fatalf("Failed to connect to gRPC server at %s: %v. Ensure server is running.", grpcServerAddress, err)
	}
	defer conn.Close()

	var successCount int64
	var failureCount int64
	var wg sync.WaitGroup
	startTime := time.Now()

	fmt.Printf("Starting load test with %d users making %d requests each...\n", numUsers, requestsPerUser)

	for i := 0; i < numUsers; i++ {
		wg.Add(1)
		go func(userID int) {
			defer wg.Done()
			client := attendancev1.NewAttendanceServiceClient(conn)
			for j := 0; j < requestsPerUser; j++ {
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()

				req := &attendancev1.LoginRequest{
					Username: "testuser", // Assuming "testuser" exists
					Password: "SecurePassword123!",
				}

				resp, err := client.Login(ctx, req)
				if err != nil {
					atomic.AddInt64(&failureCount, 1)
					// t.Logf("User %d, Request %d failed: %v", userID, j, err) // Log failures if debugging
					continue
				}
				if !resp.GetSuccess() {
					atomic.AddInt64(&failureCount, 1)
					// t.Logf("User %d, Request %d succeeded but response indicated failure: %+v", userID, j, resp)
					continue
				}
				atomic.AddInt64(&successCount, 1)
			}
		}(i)
	}

	wg.Wait()
	duration := time.Since(startTime)
	totalRequests := numUsers * requestsPerUser

	fmt.Printf("\nLoad test completed in %s.\n", duration)
	fmt.Printf("Total requests: %d\n", totalRequests)
	fmt.Printf("Successful requests: %d\n", successCount)
	fmt.Printf("Failed requests: %d\n", failureCount)
	fmt.Printf("Requests per second: %.2f\n", float64(totalRequests)/duration.Seconds())

	assert.Equal(t, int64(totalRequests), successCount+failureCount, "Total requests count mismatch")
	assert.GreaterOrEqual(t, float64(successCount)/float64(totalRequests), 0.99, "Less than 99%% requests succeeded") // SC-002
}
