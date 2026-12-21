package routines_exercises

import "time"

// RoutineExercise maps to the calistenia.routines_exercises table.
type RoutineExercise struct {
	ExerciseID int64     `db:"id_exercise"`
	RoutineID  int64     `db:"id_routine"`
	CreatedAt  time.Time `db:"created_at"`
	UpdatedAt  time.Time `db:"updated_at"`
}
