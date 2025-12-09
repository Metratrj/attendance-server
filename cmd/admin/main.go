// Package main provides a CLI tool for administrative tasks.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/metratrj/attendance-server/internal/config"
	"github.com/metratrj/attendance-server/internal/domain"
	"github.com/metratrj/attendance-server/internal/repository"
	"github.com/metratrj/attendance-server/pkg/util"
)

func main() {
	usernameArg := flag.String("username", "", "Username of the student to add")
	passwordArg := flag.String("password", "", "Password for the student")
	flag.Parse()

	username := strings.TrimSpace(*usernameArg)
	password := strings.TrimSpace(*passwordArg)

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	if username == "" || password == "" {
		fmt.Println("Usage: admin -username <username> -password <password>")
		flag.PrintDefaults()
		os.Exit(1)
	}

	// Load config to get DB URL
	cfg, err := config.LoadConfig(logger)
	if err != nil {
		logger.Error("Failed to load config", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Connect to DB
	dbPool, err := repository.NewPostgresPool(ctx, cfg, logger)
	if err != nil {
		logger.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer dbPool.Close()

	// Hash Password
	hashedPassword, err := util.GeneratePasswordHash(password)
	if err != nil {
		logger.Error("Failed to hash password", "error", err)
		os.Exit(1)
	}

	// Save Student
	studentRepo := repository.NewStudentRepo(dbPool.Pool)
	student := &domain.Student{
		Username:     username,
		PasswordHash: hashedPassword,
	}

	// Check if user exists
	existing, err := studentRepo.FindByUsername(ctx, username)
	if err == nil && existing != nil {
		logger.Error("User already exists", "username", username)
		os.Exit(1)
	} else if err != nil && err != domain.ErrNotFound {
		logger.Error("Error checking for existing user", "error", err)
		os.Exit(1)
	}

	err = studentRepo.Save(ctx, student)
	if err != nil {
		logger.Error("Failed to create user", "error", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully added user: %s\n", username)
}
