package teacher

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	response "github.com/jhonny-berdeja/calistenia-api/internal/common/helpers"
)

// service is declared on the consumer side so the handler depends
// on an abstraction and not on the concrete Service.
type service interface {
	CreateStudent() string
	CreateRoutine(ctx context.Context, req CreateRoutineRequest) (RoutineResponse, error)
	CreateExercise(ctx context.Context, req CreateExerciseRequest) (ExerciseResponse, error)
	AssignExerciseToRoutine(ctx context.Context, routineID int64, req AssignExerciseRequest) (RoutineExerciseResponse, bool, error)
	AssignRoutineToStudent(ctx context.Context, studentID int64, req AssignRoutineRequest) (StudentRoutineResponse, bool, error)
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
	var req CreateRoutineRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	created, createErr := h.svc.CreateRoutine(r.Context(), req)
	switch {
	case errors.Is(createErr, ErrRoutineNameTaken):
		response.Error(w, http.StatusConflict, createErr.Error())
	case createErr != nil:
		log.Printf("create routine: %v", createErr)
		response.Error(w, http.StatusInternalServerError, "internal server error")
	default:
		response.JSON(w, http.StatusCreated, "routine created", created)
	}
}

func (h *Handler) CreateExercise(w http.ResponseWriter, r *http.Request) {
	var req CreateExerciseRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	created, createErr := h.svc.CreateExercise(r.Context(), req)
	switch {
	case errors.Is(createErr, ErrExerciseNameTaken):
		response.Error(w, http.StatusConflict, createErr.Error())
	case createErr != nil:
		log.Printf("create exercise: %v", createErr)
		response.Error(w, http.StatusInternalServerError, "internal server error")
	default:
		response.JSON(w, http.StatusCreated, "exercise created", created)
	}
}

func (h *Handler) AssignExerciseToRoutine(w http.ResponseWriter, r *http.Request) {
	routineID, _ := strconv.ParseInt(r.PathValue("routineID"), 10, 64) // already validated by the middleware

	var req AssignExerciseRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	assigned, created, assignErr := h.svc.AssignExerciseToRoutine(r.Context(), routineID, req)
	switch {
	case errors.Is(assignErr, ErrRoutineNotFound), errors.Is(assignErr, ErrExerciseNotFound):
		response.Error(w, http.StatusNotFound, assignErr.Error())
	case assignErr != nil:
		log.Printf("assign exercise to routine: %v", assignErr)
		response.Error(w, http.StatusInternalServerError, "internal server error")
	case !created:
		response.JSON(w, http.StatusOK, "exercise was already assigned to the routine", assigned)
	default:
		response.JSON(w, http.StatusCreated, "exercise assigned to routine", assigned)
	}
}

func (h *Handler) AssignRoutineToStudent(w http.ResponseWriter, r *http.Request) {
	studentID, _ := strconv.ParseInt(r.PathValue("studentID"), 10, 64) // already validated by the middleware

	var req AssignRoutineRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	assigned, created, assignErr := h.svc.AssignRoutineToStudent(r.Context(), studentID, req)
	switch {
	case errors.Is(assignErr, ErrStudentNotFound), errors.Is(assignErr, ErrRoutineNotFound):
		response.Error(w, http.StatusNotFound, assignErr.Error())
	case assignErr != nil:
		log.Printf("assign routine to student: %v", assignErr)
		response.Error(w, http.StatusInternalServerError, "internal server error")
	case !created:
		response.JSON(w, http.StatusOK, "routine was already assigned to the student", assigned)
	default:
		response.JSON(w, http.StatusCreated, "routine assigned to student", assigned)
	}
}

func writeMessage(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(MessageResponse{Message: msg})
}
