package teacher

type CreateExerciseRequest struct {
	Name string `json:"name"`
}

type ExerciseResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type CreateRoutineRequest struct {
	Name string `json:"name"`
}

type RoutineResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type AssignExerciseRequest struct {
	ExerciseID int64 `json:"exercise_id"`
}

type RoutineExerciseResponse struct {
	RoutineID  int64 `json:"routine_id"`
	ExerciseID int64 `json:"exercise_id"`
}

type AssignRoutineRequest struct {
	RoutineID int64 `json:"routine_id"`
}

type StudentRoutineResponse struct {
	StudentID int64 `json:"student_id"`
	RoutineID int64 `json:"routine_id"`
}
