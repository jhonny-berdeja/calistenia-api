package users

import "time"

// User maps to the auth.users table.
type User struct {
	ID        int64     `db:"id"`
	Name      string    `db:"name"`
	LastName  string    `db:"last_name"`
	Email     string    `db:"email"`
	Phone     string    `db:"phone"`
	Password  string    `db:"password"` // stores a hash, never plain text
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}
