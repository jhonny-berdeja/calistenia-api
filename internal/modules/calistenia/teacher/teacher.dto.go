package teacher

type CreateExerciseRequest struct {
	Name string `json:"name" example:"Pull-up"`
}

type ExerciseResponse struct {
	ID   int64  `json:"id" example:"1"`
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
	ExerciseID int64 `json:"exercise_id" example:"1"`
}

type RoutineExerciseResponse struct {
	RoutineID  int64 `json:"routine_id" example:"1"`
	ExerciseID int64 `json:"exercise_id"`
}

type AssignRoutineRequest struct {
	RoutineID int64 `json:"routine_id"`
}

type StudentRoutineResponse struct {
	StudentID int64 `json:"student_id" example:"1"`
	RoutineID int64 `json:"routine_id"`
}

type StudentResponse struct {
	ID       int64  `json:"id" example:"1"`
	Name     string `json:"name" example:"Ana"`
	LastName string `json:"last_name" example:"Gomez"`
	Email    string `json:"email" example:"ana@example.com"`
}
