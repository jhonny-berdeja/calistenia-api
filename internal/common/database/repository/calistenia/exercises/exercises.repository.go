package exercises

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("exercise not found")

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

const getByIDQuery = `
SELECT id, name, created_at, updated_at
FROM calistenia.exercises
WHERE id = $1`

func (r *Repository) GetByID(ctx context.Context, id int64) (*Exercise, error) {
	rows, queryErr := r.pool.Query(ctx, getByIDQuery, id)
	if queryErr != nil {
		return nil, fmt.Errorf("query exercise by id: %w", queryErr)
	}

	exercise, collectErr := pgx.CollectOneRow(rows, pgx.RowToStructByName[Exercise])
	if errors.Is(collectErr, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if collectErr != nil {
		return nil, fmt.Errorf("get exercise by id: %w", collectErr)
	}

	return &exercise, nil
}

const createQuery = `
INSERT INTO calistenia.exercises (name)
VALUES ($1)
RETURNING id, name, created_at, updated_at`

func (r *Repository) Create(ctx context.Context, name string) (*Exercise, error) {
	rows, queryErr := r.pool.Query(ctx, createQuery, name)
	if queryErr != nil {
		return nil, fmt.Errorf("insert exercise: %w", queryErr)
	}

	created, collectErr := pgx.CollectOneRow(rows, pgx.RowToStructByName[Exercise])
	if collectErr != nil {
		return nil, fmt.Errorf("create exercise: %w", collectErr)
	}

	return &created, nil
}

const existsByNameQuery = `SELECT EXISTS (SELECT 1 FROM calistenia.exercises WHERE lower(name) = lower($1))`

func (r *Repository) ExistsByName(ctx context.Context, name string) (bool, error) {
	var exists bool
	if scanErr := r.pool.QueryRow(ctx, existsByNameQuery, name).Scan(&exists); scanErr != nil {
		return false, fmt.Errorf("check exercise exists by name: %w", scanErr)
	}
	return exists, nil
}

const listQuery = `
SELECT id, name, created_at, updated_at
FROM calistenia.exercises
ORDER BY name`

func (r *Repository) List(ctx context.Context) ([]Exercise, error) {
	rows, queryErr := r.pool.Query(ctx, listQuery)
	if queryErr != nil {
		return nil, fmt.Errorf("query exercises: %w", queryErr)
	}

	list, collectErr := pgx.CollectRows(rows, pgx.RowToStructByName[Exercise])
	if collectErr != nil {
		return nil, fmt.Errorf("list exercises: %w", collectErr)
	}

	return list, nil
}
