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
