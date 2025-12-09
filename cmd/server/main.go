package main

import (
	"context"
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
	"github.com/metratrj/attendance-server/pkg/protocol/v1"
	"google.golang.org/grpc"
)

func main() {
	// Setup logger
	logger := logging.NewLogger("info", os.Stdout) // Default info, will be overridden by config

	// Load configuration
	cfg, err := config.LoadConfig(logger)
	if err != nil {
		logger.Error("Failed to load configuration", "error", err)
		os.Exit(1)
	}

	// Override logger level if specified in config
	logger = logging.NewLogger(cfg.LogLevel, os.Stdout)
	slog.SetDefault(logger) // Ensure default logger also has correct level

	logger.Info("Starting Attendance Login Server", "app_env", cfg.AppEnv, "port", cfg.Port)

	// Database Migrations
	if err := repository.RunMigrations(cfg.DatabaseURL, logger); err != nil {
		logger.Error("Failed to run database migrations", "error", err)
		os.Exit(1)
	}

	// Setup Database Pool
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // Ensure context is cancelled when main exits

	dbPool, err := repository.NewPostgresPool(ctx, cfg, logger)
	if err != nil {
		logger.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer dbPool.Close()

	// Initialize Repositories
	studentRepo := repository.NewStudentRepo(dbPool.Pool)
	attendanceRepo := repository.NewAttendanceRepo(dbPool.Pool)
	configRepo := repository.NewConfigRepo(dbPool.Pool)

	// Initialize Services
	authService := service.NewAuthService(studentRepo, attendanceRepo, configRepo, logger, cfg.JWTSecret)

	// Initialize gRPC Handler
	grpcHandler := handler.NewGRPCHandler(authService, logger)

	// Create gRPC Server
	grpcServer := grpc.NewServer()
	v1.RegisterAttendanceServiceServer(grpcServer, grpcHandler)

	// Start listening for gRPC requests
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Port))
	if err != nil {
		logger.Error("Failed to listen for gRPC", "error", err, "port", cfg.Port)
		os.Exit(1)
	}

	logger.Info("gRPC server listening", "address", lis.Addr().String())

	// Graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			logger.Error("gRPC server failed to serve", "error", err)
			close(stop) // Signal shutdown on error
		}
	}()

	<-stop // Wait for OS signal

	logger.Info("Shutting down gRPC server gracefully...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), time.Duration(cfg.ServerShutdownTimeoutSeconds)*time.Second)
	defer shutdownCancel()

	// Stop gRPC server (stops accepting new requests, waits for active requests to finish)
	grpcServer.GracefulStop()
	logger.Info("gRPC server stopped.")

	// Perform any other cleanup here if necessary
	logger.Info("Server shutdown complete.")
}
