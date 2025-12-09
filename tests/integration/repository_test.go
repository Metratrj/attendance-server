package integration_test

import (
	"context"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/metratrj/attendance-server/internal/domain"
	"github.com/metratrj/attendance-server/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	testDB *repository.PostgresDB
	logger *slog.Logger
)

func TestMain(m *testing.M) {
	// Setup test logger
	logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))

	// Get database URL from environment
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:Henning1998@localhost:5432/postgres?sslmode=disable"
		logger.Warn("DATABASE_URL not set, using default for integration tests: %s")
	}

	// Run migrations and connect to the database
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Use the migration setup from internal/repository/db.go
	// For integration tests, we need to ensure the test_db is created and clean.
	// This part needs a separate test harness (e.g. Testcontainers)
	// For now, we assume migrations are run and DB is ready externally or by a Testcontainers setup.

	// Create a raw pgxpool connection first for tests
	config, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		logger.Error("Failed to parse test DB URL", "error", err)
		os.Exit(1)
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		logger.Error("Failed to create test DB pool", "error", err)
		os.Exit(1)
	}
	testDB = &repository.PostgresDB{Pool: pool, Log: logger}
	defer testDB.Close()

	if err = testDB.Pool.Ping(ctx); err != nil {
		logger.Error("Failed to ping test DB", "error", err)
		os.Exit(1)
	}

	logger.Info("Test database connection established. Running migrations if necessary.")
	// Here you would typically run clean/migrate for the test database
	// For brevity, assuming a clean test DB with schema already applied from 001 and 001a.

	student := &domain.Student{
		ID:           uuid.Nil,
		Username:     "testuser",
		PasswordHash: "$argon2id$v=19$m=65536,t=1,p=4$Our6gsMYBuNtVBSmfeltoA$gAL4aK3pcS6+ctc84IWgf/d88IC3wob35LzJCN+2zV4",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	repo := repository.NewStudentRepo(testDB.Pool)
	err = repo.Save(ctx, student)

	// Run tests
	code := m.Run()

	// Teardown (optional: clean database after tests)
	os.Exit(code)
}

// clearDB clears test data from tables to ensure test independence.
func clearDB(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	_, err := pool.Exec(ctx, "TRUNCATE students, attendance_records, daily_configurations RESTART IDENTITY CASCADE;")
	require.NoError(t, err, "Failed to truncate tables")
}

func TestStudentRepository_SaveAndFindByUsername(t *testing.T) {
	ctx := context.Background()
	clearDB(t, ctx, testDB.Pool)

	repo := repository.NewStudentRepo(testDB.Pool)
	username := "teststudent"
	passwordHash := "testpasswordhash" // In real test, use proper hash
	student := &domain.Student{
		ID:           uuid.Nil,
		Username:     username,
		PasswordHash: passwordHash,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	err := repo.Save(ctx, student)
	require.NoError(t, err, "Failed to save student")

	foundStudent, err := repo.FindByUsername(ctx, username)
	require.NoError(t, err, "Failed to find student by username")
	require.NotNil(t, foundStudent)
	assert.Equal(t, student.ID, foundStudent.ID)
	assert.Equal(t, student.Username, foundStudent.Username)
	assert.Equal(t, student.PasswordHash, foundStudent.PasswordHash)

	// Test FindByID
	foundStudentByID, err := repo.FindByID(ctx, student.ID)
	require.NoError(t, err, "Failed to find student by ID")
	require.NotNil(t, foundStudentByID)
	assert.Equal(t, student.ID, foundStudentByID.ID)
}

func TestAttendanceRepository_SaveAndFindLatest(t *testing.T) {
	ctx := context.Background()
	clearDB(t, ctx, testDB.Pool)

	studentRepo := repository.NewStudentRepo(testDB.Pool)
	student := &domain.Student{
		ID:           uuid.Nil,
		Username:     "attendancestudent",
		PasswordHash: "attendhash",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	err := studentRepo.Save(ctx, student)
	require.NoError(t, err, "Failed to save student for attendance test")

	attendanceRepo := repository.NewAttendanceRepo(testDB.Pool)
	loginTime := time.Now()
	record := &domain.AttendanceRecord{
		ID:           uuid.Nil,
		StudentID:    student.ID,
		LoginTime:    loginTime,
		Status:       domain.StatusPresent,
		IsReLogin:    false,
		SessionToken: "testtoken123",
		CreatedAt:    time.Now(),
	}

	err = attendanceRepo.Save(ctx, record)
	require.NoError(t, err, "Failed to save attendance record")

	foundRecord, err := attendanceRepo.FindLatestByStudentIDForDate(ctx, student.ID, loginTime)
	require.NoError(t, err, "Failed to find latest attendance record")
	require.NotNil(t, foundRecord)
	assert.Equal(t, record.ID, foundRecord.ID)
	assert.Equal(t, record.Status, foundRecord.Status)
}

func TestConfigRepository_GetLateCutoffForDate(t *testing.T) {
	ctx := context.Background()
	clearDB(t, ctx, testDB.Pool)

	repo := repository.NewConfigRepo(testDB.Pool)
	testDate := time.Date(2025, time.December, 9, 0, 0, 0, 0, time.UTC)
	testCutoff := time.Date(1, 1, 01, 8, 30, 0, 0, time.UTC) // 8:30 AM

	// Insert a configuration
	_, err := testDB.Pool.Exec(ctx,
		"INSERT INTO daily_configurations (date, late_cutoff_time) VALUES ($1, $2)",
		testDate, testCutoff)
	require.NoError(t, err, "Failed to insert daily configuration")

	foundConfig, err := repo.GetLateCutoffForDate(ctx, testDate)
	require.NoError(t, err, "Failed to get late cutoff for date")
	require.NotNil(t, foundConfig)
	assert.Equal(t, testDate.Year(), foundConfig.Date.Year())
	assert.Equal(t, testDate.Month(), foundConfig.Date.Month())
	assert.Equal(t, testDate.Day(), foundConfig.Date.Day())
	assert.Equal(t, testCutoff.In(time.Local).Hour(), foundConfig.LateCutoffTime.In(time.Local).Hour())
	assert.Equal(t, testCutoff.In(time.Local).Minute(), foundConfig.LateCutoffTime.In(time.Local).Minute())
}
