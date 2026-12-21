package routines_exercises

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("routine exercise not found")

var ErrAlreadyExists = errors.New("link already exists")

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
