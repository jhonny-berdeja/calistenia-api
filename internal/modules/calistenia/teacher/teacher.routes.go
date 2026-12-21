package teacher

import "net/http"

func Routes() http.Handler {
	h := NewHandler(NewService())

	mux := http.NewServeMux()
	mux.HandleFunc("POST /students", h.CreateStudent)
	mux.HandleFunc("POST /routines", h.CreateRoutine)
	mux.HandleFunc("POST /exercises", h.CreateExercise)
	mux.HandleFunc("POST /routines/{routineID}/exercises", h.AssignExerciseToRoutine)
	mux.HandleFunc("POST /students/{studentID}/routines", h.AssignRoutineToStudent)
	return RequireTeacher(mux)
}
