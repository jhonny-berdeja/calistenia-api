package users_routines

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("user routine not found")

var ErrAlreadyExists = errors.New("link already exists")

const uniqueViolation = "23505"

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

func (r *Repository) GetByIDs(ctx context.Context, userID, routineID int64) (*UserRoutine, error) {
	rows, queryErr := r.pool.Query(ctx, getByIDsQuery, userID, routineID)
	if queryErr != nil {
		return nil, fmt.Errorf("query user routine by ids: %w", queryErr)
	}

	userRoutine, collectErr := pgx.CollectOneRow(rows, pgx.RowToStructByName[UserRoutine])
	if errors.Is(collectErr, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if collectErr != nil {
		return nil, fmt.Errorf("get user routine by ids: %w", collectErr)
	}

	return &userRoutine, nil
}

const createQuery = `
INSERT INTO calistenia.users_routines (id_user, id_routine)
VALUES ($1, $2)
RETURNING id_user, id_routine, created_at, updated_at`

func (r *Repository) Create(ctx context.Context, userID, routineID int64) (*UserRoutine, error) {
	rows, queryErr := r.pool.Query(ctx, createQuery, userID, routineID)
	if queryErr != nil {
		return nil, fmt.Errorf("insert user routine: %w", queryErr)
	}

	created, collectErr := pgx.CollectOneRow(rows, pgx.RowToStructByName[UserRoutine])
	if collectErr != nil {
		var pgErr *pgconn.PgError
		if errors.As(collectErr, &pgErr) && pgErr.Code == uniqueViolation {
			return nil, ErrAlreadyExists
		}
		return nil, fmt.Errorf("create user routine: %w", collectErr)
	}

	return &created, nil
}

const listRoutinesWithExercisesQuery = `
SELECT r.id AS routine_id, r.name AS routine_name, e.id AS exercise_id, e.name AS exercise_name
FROM calistenia.users_routines ur
JOIN calistenia.routines r ON r.id = ur.id_routine
LEFT JOIN calistenia.routines_exercises re ON re.id_routine = r.id
LEFT JOIN calistenia.exercises e ON e.id = re.id_exercise
WHERE ur.id_user = $1
ORDER BY r.name, r.id, e.name`

func (r *Repository) ListRoutinesWithExercises(ctx context.Context, userID int64) ([]RoutineExerciseRow, error) {
	rows, queryErr := r.pool.Query(ctx, listRoutinesWithExercisesQuery, userID)
	if queryErr != nil {
		return nil, fmt.Errorf("query routines with exercises by user id: %w", queryErr)
	}

	list, collectErr := pgx.CollectRows(rows, pgx.RowToStructByName[RoutineExerciseRow])
	if collectErr != nil {
		return nil, fmt.Errorf("list routines with exercises by user id: %w", collectErr)
	}

	return list, nil
}
