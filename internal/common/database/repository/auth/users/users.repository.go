package users

import (
	"context"
	"errors"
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

const getByIDQuery = `
SELECT id, name, last_name, email, phone, password, created_at, updated_at
FROM auth.users
WHERE id = $1`

const createQuery = `
INSERT INTO auth.users (name, last_name, email, phone, password)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, name, last_name, email, phone, password, created_at, updated_at`

const existsByEmailQuery = `SELECT EXISTS (SELECT 1 FROM auth.users WHERE email = $1)`

const existsByPhoneQuery = `SELECT EXISTS (SELECT 1 FROM auth.users WHERE phone = $1)`

// ErrNotFound is returned when no user matches the query.
var ErrNotFound = errors.New("user not found")

// GetByID returns the user with the given id, or ErrNotFound when there is none.
func (r *Repository) GetByID(ctx context.Context, id int64) (*User, error) {
	rows, queryErr := r.pool.Query(ctx, getByIDQuery, id)
	if queryErr != nil {
		return nil, fmt.Errorf("query user by id: %w", queryErr)
	}

	user, collectErr := pgx.CollectOneRow(rows, pgx.RowToStructByName[User])
	if errors.Is(collectErr, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if collectErr != nil {
		return nil, fmt.Errorf("get user by id: %w", collectErr)
	}

	return &user, nil
}

// Create inserts a new user and returns the stored row, with its generated id and dates.
// ID, CreatedAt and UpdatedAt of the given user are ignored.
func (r *Repository) Create(ctx context.Context, user User) (*User, error) {
	rows, queryErr := r.pool.Query(ctx, createQuery,
		user.Name, user.LastName, user.Email, user.Phone, user.Password)
	if queryErr != nil {
		return nil, fmt.Errorf("query create user: %w", queryErr)
	}

	created, collectErr := pgx.CollectOneRow(rows, pgx.RowToStructByName[User])
	if collectErr != nil {
		return nil, fmt.Errorf("create user: %w", collectErr)
	}

	return &created, nil
}

// ExistsByEmail reports whether a user with the given email already exists.
func (r *Repository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var exists bool
	if scanErr := r.pool.QueryRow(ctx, existsByEmailQuery, email).Scan(&exists); scanErr != nil {
		return false, fmt.Errorf("check user exists by email: %w", scanErr)
	}
	return exists, nil
}

// ExistsByPhone reports whether a user with the given phone already exists.
func (r *Repository) ExistsByPhone(ctx context.Context, phone string) (bool, error) {
	var exists bool
	if scanErr := r.pool.QueryRow(ctx, existsByPhoneQuery, phone).Scan(&exists); scanErr != nil {
		return false, fmt.Errorf("check user exists by phone: %w", scanErr)
	}
	return exists, nil
}

const getByEmailQuery = `
SELECT id, name, last_name, email, phone, password, created_at, updated_at
FROM auth.users
WHERE email = $1`

// GetByEmail returns the user with the given email.
// It returns ErrNotFound when no user matches.
func (r *Repository) GetByEmail(ctx context.Context, email string) (*User, error) {
	rows, queryErr := r.pool.Query(ctx, getByEmailQuery, email)
	if queryErr != nil {
		return nil, fmt.Errorf("query user by email: %w", queryErr)
	}

	user, collectErr := pgx.CollectOneRow(rows, pgx.RowToStructByName[User])
	if errors.Is(collectErr, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if collectErr != nil {
		return nil, fmt.Errorf("get user by email: %w", collectErr)
	}

	return &user, nil
}
