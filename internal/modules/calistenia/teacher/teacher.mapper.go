package teacher

import (
	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/calistenia/routines_exercises"
	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/calistenia/users_routines"
)

func ToRoutineExerciseResponse(link routines_exercises.RoutineExercise) RoutineExerciseResponse {
	return RoutineExerciseResponse{
		RoutineID:  link.RoutineID,
		ExerciseID: link.ExerciseID,
	}
}

func ToStudentRoutineResponse(link users_routines.UserRoutine) StudentRoutineResponse {
	return StudentRoutineResponse{
		StudentID: link.UserID,
		RoutineID: link.RoutineID,
	}
}
