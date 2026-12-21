package groups_users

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
SELECT id_group, id_user, created_at, updated_at
FROM calistenia.groups_users
WHERE id_group = $1 AND id_user = $2`

// GetByIDs returns the group-user link identified by its composite key.
// The error wraps pgx.ErrNoRows when no link matches.
func (r *Repository) GetByIDs(ctx context.Context, groupID, userID int64) (*GroupUser, error) {
	rows, queryErr := r.pool.Query(ctx, getByIDsQuery, groupID, userID)
	if queryErr != nil {
		return nil, fmt.Errorf("query group user by ids: %w", queryErr)
	}

	groupUser, collectErr := pgx.CollectOneRow(rows, pgx.RowToStructByName[GroupUser])
	if collectErr != nil {
		return nil, fmt.Errorf("get group user by ids: %w", collectErr)
	}

	return &groupUser, nil
}
