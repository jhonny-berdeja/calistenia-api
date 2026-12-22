package student

type ExerciseResponse struct {
	ID   int64  `json:"id" example:"1"`
	Name string `json:"name" example:"Pull-up"`
}

type RoutineResponse struct {
	ID        int64              `json:"id" example:"1"`
	Name      string             `json:"name" example:"Upper body"`
	Exercises []ExerciseResponse `json:"exercises"`
}
