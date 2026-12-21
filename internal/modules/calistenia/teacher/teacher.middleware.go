package teacher

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	response "github.com/jhonny-berdeja/calistenia-api/internal/common/helpers"
)

const maxBodyBytes = 1 << 20 // 1 MiB

// RequireTeacher will check that the authenticated user has the teacher role.
// For now it lets every request through.
func RequireTeacher(next http.Handler) http.Handler {
	return next
}

// ValidateName rejects the request with 400 Bad Request unless the body is
// valid JSON with a name that is not blank. It is shared by the endpoints that
// create something identified by a name (routines and exercises).
func ValidateName(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req, ok := decodeBody[CreateRoutineRequest](w, r)
		if !ok {
			return
		}
		if strings.TrimSpace(req.Name) == "" {
			response.Error(w, http.StatusBadRequest, "missing required fields: name")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// ValidateAssignExercise checks the routine id of the path and the exercise id of the body.
func ValidateAssignExercise(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !validPathID(r.PathValue("routineID")) {
			response.Error(w, http.StatusBadRequest, "invalid routine id")
			return
		}

		req, ok := decodeBody[AssignExerciseRequest](w, r)
		if !ok {
			return
		}
		if req.ExerciseID <= 0 {
			response.Error(w, http.StatusBadRequest, "missing required fields: exercise_id")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// ValidateAssignRoutine checks the student id of the path and the routine id of the body.
func ValidateAssignRoutine(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !validPathID(r.PathValue("studentID")) {
			response.Error(w, http.StatusBadRequest, "invalid student id")
			return
		}

		req, ok := decodeBody[AssignRoutineRequest](w, r)
		if !ok {
			return
		}
		if req.RoutineID <= 0 {
			response.Error(w, http.StatusBadRequest, "missing required fields: routine_id")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// validPathID reports whether the value is a positive int64.
func validPathID(raw string) bool {
	id, parseErr := strconv.ParseInt(raw, 10, 64)
	return parseErr == nil && id > 0
}

// decodeBody reads the JSON body into T and puts the body back so the next
// handler can read it again. On failure it writes the 400 response itself and
// returns false.
func decodeBody[T any](w http.ResponseWriter, r *http.Request) (T, bool) {
	var req T

	body, readErr := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if readErr != nil {
		response.Error(w, http.StatusBadRequest, "could not read request body")
		return req, false
	}
	if decodeErr := json.Unmarshal(body, &req); decodeErr != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return req, false
	}

	r.Body = io.NopCloser(bytes.NewReader(body))
	return req, true
}
