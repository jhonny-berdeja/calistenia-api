package roles

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound is returned when no role matches the lookup.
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

const getByNameQuery = `
SELECT id, name, created_at, updated_at
FROM auth.roles
WHERE name = $1`

// GetByName returns the role with the given name.
// It returns ErrNotFound when no role matches.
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

// GetNamesByUserID returns the names of the roles assigned to the user.
// The result is empty when the user has no roles.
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
