package users_routines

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
SELECT id_user, id_routine, created_at, updated_at
FROM calistenia.users_routines
WHERE id_user = $1 AND id_routine = $2`

// GetByIDs returns the user-routine link identified by its composite key.
// The error wraps pgx.ErrNoRows when no link matches.
func (r *Repository) GetByIDs(ctx context.Context, userID, routineID int64) (*UserRoutine, error) {
	rows, queryErr := r.pool.Query(ctx, getByIDsQuery, userID, routineID)
	if queryErr != nil {
		return nil, fmt.Errorf("query user routine by ids: %w", queryErr)
	}

	userRoutine, collectErr := pgx.CollectOneRow(rows, pgx.RowToStructByName[UserRoutine])
	if collectErr != nil {
		return nil, fmt.Errorf("get user routine by ids: %w", collectErr)
	}

	return &userRoutine, nil
}
