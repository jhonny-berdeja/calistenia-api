package roles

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
FROM auth.roles
WHERE id = $1`

// GetByID returns the role with the given id.
// The error wraps pgx.ErrNoRows when no role matches.
func (r *Repository) GetByID(ctx context.Context, id int64) (*Role, error) {
	rows, queryErr := r.pool.Query(ctx, getByIDQuery, id)
	if queryErr != nil {
		return nil, fmt.Errorf("query role by id: %w", queryErr)
	}

	role, collectErr := pgx.CollectOneRow(rows, pgx.RowToStructByName[Role])
	if collectErr != nil {
		return nil, fmt.Errorf("get role by id: %w", collectErr)
	}

	return &role, nil
}
