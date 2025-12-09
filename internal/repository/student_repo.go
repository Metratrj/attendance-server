package repository

import (
	"context"
	"fmt"
	"github.com/metratrj/attendance-server/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// StudentRepo implements domain.StudentRepository for PostgreSQL.
type StudentRepo struct {
	db *pgxpool.Pool
}

// NewStudentRepo creates a new StudentRepo.
func NewStudentRepo(db *pgxpool.Pool) *StudentRepo {
	return &StudentRepo{db: db}
}

// FindByID finds a student by their ID.
func (r *StudentRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.Student, error) {
	// TODO: Implement actual database query
	return nil, fmt.Errorf("not implemented")
}

// FindByUsername finds a student by their username.
func (r *StudentRepo) FindByUsername(ctx context.Context, username string) (*domain.Student, error) {
	// TODO: Implement actual database query
	return nil, fmt.Errorf("not implemented")
}

// Save saves a student record.
func (r *StudentRepo) Save(ctx context.Context, student *domain.Student) error {
	// TODO: Implement actual database insert/update
	return fmt.Errorf("not implemented")
}
