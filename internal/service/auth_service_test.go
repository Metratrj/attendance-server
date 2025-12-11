package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/metratrj/attendance-server/internal/domain"
	"github.com/metratrj/attendance-server/internal/service"
	"github.com/metratrj/attendance-server/pkg/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"log/slog"
	"os"
)

// Mocks
type MockStudentRepo struct {
	mock.Mock
}

func (m *MockStudentRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.Student, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Student), args.Error(1)
}

func (m *MockStudentRepo) FindByUsername(ctx context.Context, username string) (*domain.Student, error) {
	args := m.Called(ctx, username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Student), args.Error(1)
}

func (m *MockStudentRepo) Save(ctx context.Context, student *domain.Student) error {
	args := m.Called(ctx, student)
	return args.Error(0)
}

type MockAttendanceRepo struct {
	mock.Mock
}

func (m *MockAttendanceRepo) Save(ctx context.Context, record *domain.AttendanceRecord) error {
	args := m.Called(ctx, record)
	return args.Error(0)
}

func (m *MockAttendanceRepo) FindLatestByStudentIDForDate(ctx context.Context, studentID uuid.UUID, date time.Time) (*domain.AttendanceRecord, error) {
	args := m.Called(ctx, studentID, date)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.AttendanceRecord), args.Error(1)
}

type MockConfigRepo struct {
	mock.Mock
}

func (m *MockConfigRepo) GetLateCutoffForDate(ctx context.Context, date time.Time) (*domain.DailyConfiguration, error) {
	args := m.Called(ctx, date)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.DailyConfiguration), args.Error(1)
}

func TestAuthService_Login(t *testing.T) {
	// Logger (Discard)
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	// Setup data
	password := "securePass123"
	hashedPassword, _ := util.GeneratePasswordHash(password)
	studentID := uuid.New()
	student := &domain.Student{
		ID:           studentID,
		Username:     "testuser",
		PasswordHash: hashedPassword,
	}

	tests := []struct {
		name          string
		username      string
		password      string
		setupMocks    func(*MockStudentRepo, *MockAttendanceRepo, *MockConfigRepo)
		expectedToken bool
		expectedError string
	}{
		{
			name:     "Success - Present",
			username: "testuser",
			password: password,
			setupMocks: func(ms *MockStudentRepo, ma *MockAttendanceRepo, mc *MockConfigRepo) {
				ms.On("FindByUsername", mock.Anything, "testuser").Return(student, nil)

				// Latest record not found (first login)
				ma.On("FindLatestByStudentIDForDate", mock.Anything, studentID, mock.Anything).Return(nil, domain.ErrNotFound)

				// Config found, time is BEFORE cutoff (we assume test runs fast enough or we'd mock time)
				// Since we can't easily mock time.Now() inside the service without DI,
				// we will ensure the cutoff is well in the future.
				cutoff := time.Now().Add(1 * time.Hour)
				mc.On("GetLateCutoffForDate", mock.Anything, mock.Anything).Return(&domain.DailyConfiguration{
					LateCutoffTime: cutoff,
				}, nil)

				ma.On("Save", mock.Anything, mock.MatchedBy(func(r *domain.AttendanceRecord) bool {
					return r.Status == domain.StatusPresent && !r.IsReLogin && r.StudentID == studentID
				})).Return(nil)
			},
			expectedToken: true,
			expectedError: "",
		},
		{
			name:     "Success - Late",
			username: "testuser",
			password: password,
			setupMocks: func(ms *MockStudentRepo, ma *MockAttendanceRepo, mc *MockConfigRepo) {
				ms.On("FindByUsername", mock.Anything, "testuser").Return(student, nil)
				ma.On("FindLatestByStudentIDForDate", mock.Anything, studentID, mock.Anything).Return(nil, domain.ErrNotFound)

				// Cutoff was in the past
				cutoff := time.Now().Add(-1 * time.Hour)
				mc.On("GetLateCutoffForDate", mock.Anything, mock.Anything).Return(&domain.DailyConfiguration{
					LateCutoffTime: cutoff,
				}, nil)

				ma.On("Save", mock.Anything, mock.MatchedBy(func(r *domain.AttendanceRecord) bool {
					return r.Status == domain.StatusLate
				})).Return(nil)
			},
			expectedToken: true,
			expectedError: "",
		},
		{
			name:     "User Not Found",
			username: "unknown",
			password: "password",
			setupMocks: func(ms *MockStudentRepo, ma *MockAttendanceRepo, mc *MockConfigRepo) {
				ms.On("FindByUsername", mock.Anything, "unknown").Return(nil, domain.ErrNotFound)
			},
			expectedToken: false,
			expectedError: "invalid credentials",
		},
		{
			name:     "Wrong Password",
			username: "testuser",
			password: "wrongpassword",
			setupMocks: func(ms *MockStudentRepo, ma *MockAttendanceRepo, mc *MockConfigRepo) {
				ms.On("FindByUsername", mock.Anything, "testuser").Return(student, nil)
			},
			expectedToken: false,
			expectedError: "invalid credentials",
		},
		{
			name:     "Repo Error",
			username: "testuser",
			password: password,
			setupMocks: func(ms *MockStudentRepo, ma *MockAttendanceRepo, mc *MockConfigRepo) {
				ms.On("FindByUsername", mock.Anything, "testuser").Return(nil, errors.New("db error"))
			},
			expectedToken: false,
			expectedError: "authentication failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ms := new(MockStudentRepo)
			ma := new(MockAttendanceRepo)
			mc := new(MockConfigRepo)

			tt.setupMocks(ms, ma, mc)

			svc := service.NewAuthService(ms, ma, mc, logger, "secret")
			token, err := svc.Login(context.Background(), tt.username, tt.password)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Empty(t, token)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, token)
			}

			ms.AssertExpectations(t)
			ma.AssertExpectations(t)
			mc.AssertExpectations(t)
		})
	}
}
