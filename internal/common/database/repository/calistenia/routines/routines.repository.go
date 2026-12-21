package routines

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
FROM calistenia.routines
WHERE id = $1`

// GetByID returns the routine with the given id.
// The error wraps pgx.ErrNoRows when no routine matches.
func (r *Repository) GetByID(ctx context.Context, id int64) (*Routine, error) {
	rows, queryErr := r.pool.Query(ctx, getByIDQuery, id)
	if queryErr != nil {
		return nil, fmt.Errorf("query routine by id: %w", queryErr)
	}

	routine, collectErr := pgx.CollectOneRow(rows, pgx.RowToStructByName[Routine])
	if collectErr != nil {
		return nil, fmt.Errorf("get routine by id: %w", collectErr)
	}

	return &routine, nil
}
