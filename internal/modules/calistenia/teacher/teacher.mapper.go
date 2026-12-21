package teacher

import (
	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/calistenia/routines_exercises"
	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/calistenia/users_routines"
)

// ToRoutineExerciseResponse converts a stored routine-exercise link into the data returned to the client.
func ToRoutineExerciseResponse(link routines_exercises.RoutineExercise) RoutineExerciseResponse {
	return RoutineExerciseResponse{
		RoutineID:  link.RoutineID,
		ExerciseID: link.ExerciseID,
	}
}

// ToStudentRoutineResponse converts a stored user-routine link into the data returned to the client.
func ToStudentRoutineResponse(link users_routines.UserRoutine) StudentRoutineResponse {
	return StudentRoutineResponse{
		StudentID: link.UserID,
		RoutineID: link.RoutineID,
	}
}
