// Package repository provides data access logic for various entities.
package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/metratrj/attendance-server/internal/domain"
)

// StudentRepo implements domain.StudentRepository for PostgreSQL.
type StudentRepo struct {
	db *pgxpool.Pool
}

// NewStudentRepo creates a new StudentRepo with the given PostgreSQL connection pool.
func NewStudentRepo(db *pgxpool.Pool) *StudentRepo {
	return &StudentRepo{db: db}
}

// FindByID finds a student by their ID in the database.
// Returns ErrNotFound if no student is found with the given ID.
func (r *StudentRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.Student, error) {
	student := &domain.Student{}
	query := `SELECT id, username, password_hash, created_at, updated_at FROM students WHERE id = $1`
	err := r.db.QueryRow(ctx, query, id).Scan(
		&student.ID,
		&student.Username,
		&student.PasswordHash,
		&student.CreatedAt,
		&student.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to find student by ID: %w", err)
	}
	return student, nil
}

// FindByUsername finds a student by their username in the database.
// Returns ErrNotFound if no student is found with the given username.
func (r *StudentRepo) FindByUsername(ctx context.Context, username string) (*domain.Student, error) {
	student := &domain.Student{}
	query := `SELECT id, username, password_hash, created_at, updated_at FROM students WHERE username LIKE $1`
	err := r.db.QueryRow(ctx, query, username).Scan(
		&student.ID,
		&student.Username,
		&student.PasswordHash,
		&student.CreatedAt,
		&student.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to find student by username: %w", err)
	}
	return student, nil
}

// Save persists a student record to the database.
// If the student's ID is empty (uuid.Nil), it inserts a new record with a generated ID and timestamps.
// Otherwise, it updates an existing record based on its ID, updating the 'updated_at' timestamp.
func (r *StudentRepo) Save(ctx context.Context, student *domain.Student) error {
	if student.ID == uuid.Nil {
		student.ID = uuid.New()
		student.CreatedAt = time.Now()
		student.UpdatedAt = time.Now()
		query := `INSERT INTO students (id, username, password_hash, created_at, updated_at) VALUES ($1, $2, $3, $4, $5)`
		_, err := r.db.Exec(ctx, query, student.ID, student.Username, student.PasswordHash, student.CreatedAt, student.UpdatedAt)
		if err != nil {
			return fmt.Errorf("failed to insert student: %w", err)
		}
	} else {
		student.UpdatedAt = time.Now()
		query := `UPDATE students SET username = $2, password_hash = $3, updated_at = $4 WHERE id = $1`
		_, err := r.db.Exec(ctx, query, student.ID, student.Username, student.PasswordHash, student.UpdatedAt)
		if err != nil {
			return fmt.Errorf("failed to update student: %w", err)
		}
	}
	return nil
}
