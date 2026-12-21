package exercises

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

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
// The error wraps pgx.ErrNoRows when no exercise matches.
func (r *Repository) GetByID(ctx context.Context, id int64) (*Exercise, error) {
	rows, queryErr := r.pool.Query(ctx, getByIDQuery, id)
	if queryErr != nil {
		return nil, fmt.Errorf("query exercise by id: %w", queryErr)
	}

	exercise, collectErr := pgx.CollectOneRow(rows, pgx.RowToStructByName[Exercise])
	if collectErr != nil {
		return nil, fmt.Errorf("get exercise by id: %w", collectErr)
	}

	return &exercise, nil
}
