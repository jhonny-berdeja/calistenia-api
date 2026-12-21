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

var ErrNotFound = errors.New("user not found")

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

func (r *Repository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var exists bool
	if scanErr := r.pool.QueryRow(ctx, existsByEmailQuery, email).Scan(&exists); scanErr != nil {
		return false, fmt.Errorf("check user exists by email: %w", scanErr)
	}
	return exists, nil
}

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

const listByRoleNameQuery = `
SELECT u.id, u.name, u.last_name, u.email, u.phone, u.password, u.created_at, u.updated_at
FROM auth.users u
JOIN auth.users_roles ur ON ur.id_user = u.id
JOIN auth.roles r ON r.id = ur.id_role
WHERE r.name = $1
ORDER BY u.last_name, u.name`

func (r *Repository) ListByRoleName(ctx context.Context, roleName string) ([]User, error) {
	rows, queryErr := r.pool.Query(ctx, listByRoleNameQuery, roleName)
	if queryErr != nil {
		return nil, fmt.Errorf("query users by role name: %w", queryErr)
	}

	list, collectErr := pgx.CollectRows(rows, pgx.RowToStructByName[User])
	if collectErr != nil {
		return nil, fmt.Errorf("list users by role name: %w", collectErr)
	}

	return list, nil
}
