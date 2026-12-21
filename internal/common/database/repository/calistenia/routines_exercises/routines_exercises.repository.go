package routines_exercises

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
SELECT id_exercise, id_routine, created_at, updated_at
FROM calistenia.routines_exercises
WHERE id_routine = $1 AND id_exercise = $2`

// GetByIDs returns the routine-exercise link identified by its composite key.
// The error wraps pgx.ErrNoRows when no link matches.
func (r *Repository) GetByIDs(ctx context.Context, routineID, exerciseID int64) (*RoutineExercise, error) {
	rows, queryErr := r.pool.Query(ctx, getByIDsQuery, routineID, exerciseID)
	if queryErr != nil {
		return nil, fmt.Errorf("query routine exercise by ids: %w", queryErr)
	}

	routineExercise, collectErr := pgx.CollectOneRow(rows, pgx.RowToStructByName[RoutineExercise])
	if collectErr != nil {
		return nil, fmt.Errorf("get routine exercise by ids: %w", collectErr)
	}

	return &routineExercise, nil
}
