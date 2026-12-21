package users_roles

import "time"

// UserRole maps to the auth.users_roles table.
type UserRole struct {
	UserID    int64     `db:"id_user"`
	RoleID    int64     `db:"id_role"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}
