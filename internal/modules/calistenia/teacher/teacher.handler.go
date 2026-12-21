package teacher

import (
	"encoding/json"
	"net/http"
)

// service is declared on the consumer side so the handler depends
// on an abstraction and not on the concrete Service.
type service interface {
	CreateStudent() string
	CreateRoutine() string
	CreateExercise() string
	AssignExerciseToRoutine() string
	AssignRoutineToStudent() string
}

type Handler struct {
	svc service
}

func NewHandler(svc service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) CreateStudent(w http.ResponseWriter, r *http.Request) {
	writeMessage(w, h.svc.CreateStudent())
}

func (h *Handler) CreateRoutine(w http.ResponseWriter, r *http.Request) {
	writeMessage(w, h.svc.CreateRoutine())
}

func (h *Handler) CreateExercise(w http.ResponseWriter, r *http.Request) {
	writeMessage(w, h.svc.CreateExercise())
}

func (h *Handler) AssignExerciseToRoutine(w http.ResponseWriter, r *http.Request) {
	writeMessage(w, h.svc.AssignExerciseToRoutine())
}

func (h *Handler) AssignRoutineToStudent(w http.ResponseWriter, r *http.Request) {
	writeMessage(w, h.svc.AssignRoutineToStudent())
}

func writeMessage(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(MessageResponse{Message: msg})
}
