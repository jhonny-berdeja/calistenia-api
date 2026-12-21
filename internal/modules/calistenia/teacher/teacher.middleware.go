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

const maxBodyBytes = 1 << 20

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

func validPathID(raw string) bool {
	id, parseErr := strconv.ParseInt(raw, 10, 64)
	return parseErr == nil && id > 0
}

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
