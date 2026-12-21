package users_routines

import "time"

// UserRoutine maps to the calistenia.users_routines table.
type UserRoutine struct {
	UserID    int64     `db:"id_user"`
	RoutineID int64     `db:"id_routine"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}
