package users_routines

import "time"

type UserRoutine struct {
	UserID    int64     `db:"id_user"`
	RoutineID int64     `db:"id_routine"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

type RoutineExerciseRow struct {
	RoutineID    int64   `db:"routine_id"`
	RoutineName  string  `db:"routine_name"`
	ExerciseID   *int64  `db:"exercise_id"`
	ExerciseName *string `db:"exercise_name"`
}
