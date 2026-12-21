package routines_exercises

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound is returned when no link matches the lookup.
var ErrNotFound = errors.New("routine exercise not found")

// ErrAlreadyExists is returned when the link is already stored.
var ErrAlreadyExists = errors.New("link already exists")

// uniqueViolation is the PostgreSQL error code for a duplicated key.
const uniqueViolation = "23505"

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
// It returns ErrNotFound when no link matches.
func (r *Repository) GetByIDs(ctx context.Context, routineID, exerciseID int64) (*RoutineExercise, error) {
	rows, queryErr := r.pool.Query(ctx, getByIDsQuery, routineID, exerciseID)
	if queryErr != nil {
		return nil, fmt.Errorf("query routine exercise by ids: %w", queryErr)
	}

	routineExercise, collectErr := pgx.CollectOneRow(rows, pgx.RowToStructByName[RoutineExercise])
	if errors.Is(collectErr, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if collectErr != nil {
		return nil, fmt.Errorf("get routine exercise by ids: %w", collectErr)
	}

	return &routineExercise, nil
}

const createQuery = `
INSERT INTO calistenia.routines_exercises (id_routine, id_exercise)
VALUES ($1, $2)
RETURNING id_exercise, id_routine, created_at, updated_at`

// Create stores the link and returns it.
// It returns ErrAlreadyExists when the link is already stored.
func (r *Repository) Create(ctx context.Context, routineID, exerciseID int64) (*RoutineExercise, error) {
	rows, queryErr := r.pool.Query(ctx, createQuery, routineID, exerciseID)
	if queryErr != nil {
		return nil, fmt.Errorf("insert routine exercise: %w", queryErr)
	}

	created, collectErr := pgx.CollectOneRow(rows, pgx.RowToStructByName[RoutineExercise])
	if collectErr != nil {
		var pgErr *pgconn.PgError
		if errors.As(collectErr, &pgErr) && pgErr.Code == uniqueViolation {
			return nil, ErrAlreadyExists
		}
		return nil, fmt.Errorf("create routine exercise: %w", collectErr)
	}

	return &created, nil
}
