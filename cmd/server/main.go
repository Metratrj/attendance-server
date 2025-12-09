// Package main is the entry point for the Attendance Login Server application.
// It initializes configuration, sets up logging, runs database migrations,
// establishes database connections, and starts the gRPC server.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/metratrj/attendance-server/internal/config"
	"github.com/metratrj/attendance-server/internal/handler"
	"github.com/metratrj/attendance-server/internal/logging"
	"github.com/metratrj/attendance-server/internal/repository"
	"github.com/metratrj/attendance-server/internal/service"
	v1 "github.com/metratrj/attendance-server/pkg/protocol/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

func main() {
	var tlsCert string
	var tlsKey string
	flag.StringVar(&tlsCert, "tls-cert", "", "Path to TLS certificate file")
	flag.StringVar(&tlsKey, "tls-key", "", "Path to TLS key file")
	flag.Parse()

	// Setup initial logger (can be configured more fully after config is loaded)
	logger := logging.NewLogger("info", os.Stdout) // Default info level, outputs to stdout

	// Load configuration
	cfg, err := config.LoadConfig(logger)
	if err != nil {
		logger.Error("Failed to load application configuration", "error", err)
		os.Exit(1) // Exit if configuration cannot be loaded
	}

	// Re-initialize logger with level from config
	logger = logging.NewLogger(cfg.LogLevel, os.Stdout)
	slog.SetDefault(logger) // Ensure the default logger uses the configured level

	logger.Info("Starting Attendance Login Server", "app_env", cfg.AppEnv, "port", cfg.Port)

	// Database Migrations
	// Ensure migrations are run before establishing a connection pool
	if err := repository.RunMigrations(cfg.DatabaseURL, logger); err != nil {
		logger.Error("Failed to run database migrations", "error", err)
		os.Exit(1)
	}

	// Setup Database Pool
	// Use a context that can be cancelled for graceful shutdown of database operations
	dbCtx, dbCancel := context.WithCancel(context.Background())
	defer dbCancel() // Ensure context is cancelled when main exits

	dbPool, err := repository.NewPostgresPool(dbCtx, cfg, logger)
	if err != nil {
		logger.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer dbPool.Close() // Close the database pool when main exits

	// Initialize Repositories
	studentRepo := repository.NewStudentRepo(dbPool.Pool)
	attendanceRepo := repository.NewAttendanceRepo(dbPool.Pool)
	configRepo := repository.NewConfigRepo(dbPool.Pool)

	// Initialize Services
	authService := service.NewAuthService(studentRepo, attendanceRepo, configRepo, logger, cfg.JWTSecret)

	// Initialize gRPC Handler
	grpcHandler := handler.NewGRPCHandler(authService, logger)

	// Create gRPC Server
	var opts []grpc.ServerOption
	if tlsCert != "" && tlsKey != "" {
		creds, err := credentials.NewServerTLSFromFile(tlsCert, tlsKey)
		if err != nil {
			logger.Error("Failed to load TLS credentials", "error", err)
			os.Exit(1)
		}
		opts = append(opts, grpc.Creds(creds))
		logger.Info("TLS enabled", "cert", tlsCert, "key", tlsKey)
	}

	grpcServer := grpc.NewServer(opts...)
	v1.RegisterAttendanceServiceServer(grpcServer, grpcHandler)

	// Start listening for gRPC requests
	listenAddress := fmt.Sprintf(":%d", cfg.Port)
	lis, err := net.Listen("tcp", listenAddress)
	if err != nil {
		logger.Error("Failed to listen for gRPC", "error", err, "address", listenAddress)
		os.Exit(1)
	}

	logger.Info("gRPC server listening", "address", lis.Addr().String())

	// Goroutine to serve gRPC requests
	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			logger.Error("gRPC server failed to serve", "error", err)
			// Non-graceful exit if server fails to start or encounters a fatal error
			os.Exit(1)
		}
	}()

	// Graceful shutdown mechanism
	stop := make(chan os.Signal, 1)
	// Listen for SIGINT (Ctrl+C) and SIGTERM (sent by `kill` or container orchestrators)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	<-stop // Block until a signal is received

	logger.Info("Shutting down gRPC server gracefully...")
	// Create a context with a timeout for the graceful shutdown period
	_, shutdownCancel := context.WithTimeout(context.Background(), time.Duration(cfg.ServerShutdownTimeoutSeconds)*time.Second)
	defer shutdownCancel() // Ensure context is cancelled

	// gRPC server's GracefulStop waits for outstanding requests to finish
	grpcServer.GracefulStop()
	logger.Info("gRPC server stopped.")

	// Perform any other cleanup here if necessary (e.g., waiting for background goroutines)
	// dbPool.Close() is deferred, so it will be called automatically after this function exits.

	logger.Info("Server shutdown complete.")
}
