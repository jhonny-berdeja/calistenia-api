package exercises

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound is returned when no exercise matches the lookup.
var ErrNotFound = errors.New("exercise not found")

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

const getByIDQuery = `
SELECT id, name, created_at, updated_at
FROM calistenia.exercises
WHERE id = $1`

// GetByID returns the exercise with the given id.
// It returns ErrNotFound when no exercise matches.
func (r *Repository) GetByID(ctx context.Context, id int64) (*Exercise, error) {
	rows, queryErr := r.pool.Query(ctx, getByIDQuery, id)
	if queryErr != nil {
		return nil, fmt.Errorf("query exercise by id: %w", queryErr)
	}

	exercise, collectErr := pgx.CollectOneRow(rows, pgx.RowToStructByName[Exercise])
	if errors.Is(collectErr, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if collectErr != nil {
		return nil, fmt.Errorf("get exercise by id: %w", collectErr)
	}

	return &exercise, nil
}

const createQuery = `
INSERT INTO calistenia.exercises (name)
VALUES ($1)
RETURNING id, name, created_at, updated_at`

// Create inserts a exercise and returns it with the generated id and dates.
func (r *Repository) Create(ctx context.Context, name string) (*Exercise, error) {
	rows, queryErr := r.pool.Query(ctx, createQuery, name)
	if queryErr != nil {
		return nil, fmt.Errorf("insert exercise: %w", queryErr)
	}

	created, collectErr := pgx.CollectOneRow(rows, pgx.RowToStructByName[Exercise])
	if collectErr != nil {
		return nil, fmt.Errorf("create exercise: %w", collectErr)
	}

	return &created, nil
}

const existsByNameQuery = `SELECT EXISTS (SELECT 1 FROM calistenia.exercises WHERE lower(name) = lower($1))`

// ExistsByName reports whether a exercise with the given name already exists, ignoring case.
func (r *Repository) ExistsByName(ctx context.Context, name string) (bool, error) {
	var exists bool
	if scanErr := r.pool.QueryRow(ctx, existsByNameQuery, name).Scan(&exists); scanErr != nil {
		return false, fmt.Errorf("check exercise exists by name: %w", scanErr)
	}
	return exists, nil
}
