package roles

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("role not found")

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

const getByNameQuery = `
SELECT id, name, created_at, updated_at
FROM auth.roles
WHERE name = $1`

func (r *Repository) GetByName(ctx context.Context, name string) (*Role, error) {
	rows, queryErr := r.pool.Query(ctx, getByNameQuery, name)
	if queryErr != nil {
		return nil, fmt.Errorf("query role by name: %w", queryErr)
	}

	role, collectErr := pgx.CollectOneRow(rows, pgx.RowToStructByName[Role])
	if errors.Is(collectErr, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if collectErr != nil {
		return nil, fmt.Errorf("get role by name: %w", collectErr)
	}

	return &role, nil
}

const getNamesByUserIDQuery = `
SELECT r.name
FROM auth.roles r
JOIN auth.users_roles ur ON ur.id_role = r.id
WHERE ur.id_user = $1
ORDER BY r.name`

func (r *Repository) GetNamesByUserID(ctx context.Context, userID int64) ([]string, error) {
	rows, queryErr := r.pool.Query(ctx, getNamesByUserIDQuery, userID)
	if queryErr != nil {
		return nil, fmt.Errorf("query role names by user id: %w", queryErr)
	}

	names, collectErr := pgx.CollectRows(rows, pgx.RowTo[string])
	if collectErr != nil {
		return nil, fmt.Errorf("get role names by user id: %w", collectErr)
	}

	return names, nil
}
