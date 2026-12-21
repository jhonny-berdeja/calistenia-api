package users_roles

import "time"

type UserRole struct {
	UserID    int64     `db:"id_user"`
	RoleID    int64     `db:"id_role"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}
