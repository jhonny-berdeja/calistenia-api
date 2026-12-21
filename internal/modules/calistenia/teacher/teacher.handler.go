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

type service interface {
	CreateRoutine(ctx context.Context, req CreateRoutineRequest) (RoutineResponse, error)
	CreateExercise(ctx context.Context, req CreateExerciseRequest) (ExerciseResponse, error)
	AssignExerciseToRoutine(ctx context.Context, routineID int64, req AssignExerciseRequest) (RoutineExerciseResponse, bool, error)
	AssignRoutineToStudent(ctx context.Context, studentID int64, req AssignRoutineRequest) (StudentRoutineResponse, bool, error)
	ListExercises(ctx context.Context) ([]ExerciseResponse, error)
	ListRoutines(ctx context.Context) ([]RoutineResponse, error)
	ListStudents(ctx context.Context) ([]StudentResponse, error)
}

type Handler struct {
	svc service
}

func NewHandler(svc service) *Handler {
	return &Handler{svc: svc}
}

// CreateRoutine godoc
// @Summary      Create a routine
// @Description  The name must be unique, ignoring case.
// @Tags         teacher
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      teacher.CreateRoutineRequest  true  "Routine data"
// @Success      201   {object}  response.Response{data=teacher.RoutineResponse}
// @Failure      400   {object}  response.Response  "Invalid JSON or missing name"
// @Failure      401   {object}  response.Response  "Missing or invalid token"
// @Failure      403   {object}  response.Response  "The user is not a teacher"
// @Failure      409   {object}  response.Response  "A routine with that name already exists"
// @Failure      500   {object}  response.Response
// @Router       /calistenia/teacher/routines [post]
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

// CreateExercise godoc
// @Summary      Create an exercise
// @Description  The name must be unique, ignoring case.
// @Tags         teacher
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      teacher.CreateExerciseRequest  true  "Exercise data"
// @Success      201   {object}  response.Response{data=teacher.ExerciseResponse}
// @Failure      400   {object}  response.Response  "Invalid JSON or missing name"
// @Failure      401   {object}  response.Response  "Missing or invalid token"
// @Failure      403   {object}  response.Response  "The user is not a teacher"
// @Failure      409   {object}  response.Response  "An exercise with that name already exists"
// @Failure      500   {object}  response.Response
// @Router       /calistenia/teacher/exercises [post]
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

// AssignExerciseToRoutine godoc
// @Summary      Add an exercise to a routine
// @Description  Answers 201 when the link is created and 200 when the exercise was already in the routine.
// @Tags         teacher
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        routineID  path      int                             true  "Routine id"  minimum(1)
// @Param        body       body      teacher.AssignExerciseRequest  true  "Exercise to add"
// @Success      201        {object}  response.Response{data=teacher.RoutineExerciseResponse}
// @Success      200        {object}  response.Response{data=teacher.RoutineExerciseResponse}  "Already assigned"
// @Failure      400        {object}  response.Response  "Invalid id, invalid JSON or missing exercise_id"
// @Failure      401        {object}  response.Response  "Missing or invalid token"
// @Failure      403        {object}  response.Response  "The user is not a teacher"
// @Failure      404        {object}  response.Response  "Routine or exercise not found"
// @Failure      500        {object}  response.Response
// @Router       /calistenia/teacher/routines/{routineID}/exercises [post]
func (h *Handler) AssignExerciseToRoutine(w http.ResponseWriter, r *http.Request) {
	routineID, _ := strconv.ParseInt(r.PathValue("routineID"), 10, 64)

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

// AssignRoutineToStudent godoc
// @Summary      Give a routine to a student
// @Description  The target user must have the STUDENT role. Answers 201 when the link is created and 200 when the routine was already assigned.
// @Tags         teacher
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        studentID  path      int                          true  "Student id"  minimum(1)
// @Param        body       body      teacher.AssignRoutineRequest  true  "Routine to assign"
// @Success      201        {object}  response.Response{data=teacher.StudentRoutineResponse}
// @Success      200        {object}  response.Response{data=teacher.StudentRoutineResponse}  "Already assigned"
// @Failure      400        {object}  response.Response  "Invalid id, invalid JSON or missing routine_id"
// @Failure      401        {object}  response.Response  "Missing or invalid token"
// @Failure      403        {object}  response.Response  "The user is not a teacher"
// @Failure      404        {object}  response.Response  "Student or routine not found"
// @Failure      500        {object}  response.Response
// @Router       /calistenia/teacher/students/{studentID}/routines [post]
func (h *Handler) AssignRoutineToStudent(w http.ResponseWriter, r *http.Request) {
	studentID, _ := strconv.ParseInt(r.PathValue("studentID"), 10, 64)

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

// ListExercises godoc
// @Summary      List exercises
// @Description  Returns every exercise ordered by name.
// @Tags         teacher
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  response.Response{data=[]teacher.ExerciseResponse}
// @Failure      401  {object}  response.Response  "Missing or invalid token"
// @Failure      403  {object}  response.Response  "The user is not a teacher"
// @Failure      500  {object}  response.Response
// @Router       /calistenia/teacher/exercises [get]
func (h *Handler) ListExercises(w http.ResponseWriter, r *http.Request) {
	list, listErr := h.svc.ListExercises(r.Context())
	if listErr != nil {
		log.Printf("list exercises: %v", listErr)
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}
	response.JSON(w, http.StatusOK, "exercises found", list)
}

// ListRoutines godoc
// @Summary      List routines
// @Description  Returns every routine ordered by name.
// @Tags         teacher
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  response.Response{data=[]teacher.RoutineResponse}
// @Failure      401  {object}  response.Response  "Missing or invalid token"
// @Failure      403  {object}  response.Response  "The user is not a teacher"
// @Failure      500  {object}  response.Response
// @Router       /calistenia/teacher/routines [get]
func (h *Handler) ListRoutines(w http.ResponseWriter, r *http.Request) {
	list, listErr := h.svc.ListRoutines(r.Context())
	if listErr != nil {
		log.Printf("list routines: %v", listErr)
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}
	response.JSON(w, http.StatusOK, "routines found", list)
}

// ListStudents godoc
// @Summary      List students
// @Description  Returns every user with the STUDENT role, ordered by last name.
// @Tags         teacher
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  response.Response{data=[]teacher.StudentResponse}
// @Failure      401  {object}  response.Response  "Missing or invalid token"
// @Failure      403  {object}  response.Response  "The user is not a teacher"
// @Failure      500  {object}  response.Response
// @Router       /calistenia/teacher/students [get]
func (h *Handler) ListStudents(w http.ResponseWriter, r *http.Request) {
	list, listErr := h.svc.ListStudents(r.Context())
	if listErr != nil {
		log.Printf("list students: %v", listErr)
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}
	response.JSON(w, http.StatusOK, "students found", list)
}
