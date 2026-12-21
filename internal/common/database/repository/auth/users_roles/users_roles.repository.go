package users_roles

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

const getByIDsQuery = `
SELECT id_user, id_role, created_at, updated_at
FROM auth.users_roles
WHERE id_user = $1 AND id_role = $2`

// GetByIDs returns the user-role link identified by its composite key.
// The error wraps pgx.ErrNoRows when no link matches.
func (r *Repository) GetByIDs(ctx context.Context, userID, roleID int64) (*UserRole, error) {
	rows, queryErr := r.pool.Query(ctx, getByIDsQuery, userID, roleID)
	if queryErr != nil {
		return nil, fmt.Errorf("query user role by ids: %w", queryErr)
	}

	userRole, collectErr := pgx.CollectOneRow(rows, pgx.RowToStructByName[UserRole])
	if collectErr != nil {
		return nil, fmt.Errorf("get user role by ids: %w", collectErr)
	}

	return &userRole, nil
}
