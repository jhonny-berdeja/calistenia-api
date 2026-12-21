package teacher

type MessageResponse struct {
	Message string `json:"message"`
}

// CreateExerciseRequest is the body of POST /exercises.
type CreateExerciseRequest struct {
	Name string `json:"name"`
}

// ExerciseResponse is the exercise data returned to the client.
type ExerciseResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// CreateRoutineRequest is the body of POST /routines.
type CreateRoutineRequest struct {
	Name string `json:"name"`
}

// RoutineResponse is the routine data returned to the client.
type RoutineResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// AssignExerciseRequest is the body of POST /routines/{routineID}/exercises.
type AssignExerciseRequest struct {
	ExerciseID int64 `json:"exercise_id"`
}

// RoutineExerciseResponse confirms that an exercise belongs to a routine.
type RoutineExerciseResponse struct {
	RoutineID  int64 `json:"routine_id"`
	ExerciseID int64 `json:"exercise_id"`
}

// AssignRoutineRequest is the body of POST /students/{studentID}/routines.
type AssignRoutineRequest struct {
	RoutineID int64 `json:"routine_id"`
}

// StudentRoutineResponse confirms that a routine was assigned to a student.
type StudentRoutineResponse struct {
	StudentID int64 `json:"student_id"`
	RoutineID int64 `json:"routine_id"`
}
