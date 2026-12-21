package routines

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound is returned when no routine matches the lookup.
var ErrNotFound = errors.New("routine not found")

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

const getByIDQuery = `
SELECT id, name, created_at, updated_at
FROM calistenia.routines
WHERE id = $1`

// GetByID returns the routine with the given id.
// It returns ErrNotFound when no routine matches.
func (r *Repository) GetByID(ctx context.Context, id int64) (*Routine, error) {
	rows, queryErr := r.pool.Query(ctx, getByIDQuery, id)
	if queryErr != nil {
		return nil, fmt.Errorf("query routine by id: %w", queryErr)
	}

	routine, collectErr := pgx.CollectOneRow(rows, pgx.RowToStructByName[Routine])
	if errors.Is(collectErr, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if collectErr != nil {
		return nil, fmt.Errorf("get routine by id: %w", collectErr)
	}

	return &routine, nil
}

const createQuery = `
INSERT INTO calistenia.routines (name)
VALUES ($1)
RETURNING id, name, created_at, updated_at`

// Create inserts a routine and returns it with the generated id and dates.
func (r *Repository) Create(ctx context.Context, name string) (*Routine, error) {
	rows, queryErr := r.pool.Query(ctx, createQuery, name)
	if queryErr != nil {
		return nil, fmt.Errorf("insert routine: %w", queryErr)
	}

	created, collectErr := pgx.CollectOneRow(rows, pgx.RowToStructByName[Routine])
	if collectErr != nil {
		return nil, fmt.Errorf("create routine: %w", collectErr)
	}

	return &created, nil
}

const existsByNameQuery = `SELECT EXISTS (SELECT 1 FROM calistenia.routines WHERE lower(name) = lower($1))`

// ExistsByName reports whether a routine with the given name already exists, ignoring case.
func (r *Repository) ExistsByName(ctx context.Context, name string) (bool, error) {
	var exists bool
	if scanErr := r.pool.QueryRow(ctx, existsByNameQuery, name).Scan(&exists); scanErr != nil {
		return false, fmt.Errorf("check routine exists by name: %w", scanErr)
	}
	return exists, nil
}
