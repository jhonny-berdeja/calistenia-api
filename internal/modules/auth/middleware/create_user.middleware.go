package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/jhonny-berdeja/calistenia-api/internal/common/helpers"
	"github.com/jhonny-berdeja/calistenia-api/internal/modules/auth/dto"
)

const maxBodyBytes = 1 << 20 // 1 MiB

// ValidateCreateUser rejects the request with 400 Bad Request unless every
// field of the body is present and not blank.
func ValidateCreateUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, readErr := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
		if readErr != nil {
			response.Error(w, http.StatusBadRequest, "could not read request body")
			return
		}

		var req dto.CreateUserRequest
		if decodeErr := json.Unmarshal(body, &req); decodeErr != nil {
			response.Error(w, http.StatusBadRequest, "invalid JSON body")
			return
		}

		if missing := missingFields(req); len(missing) > 0 {
			response.Error(w, http.StatusBadRequest, fmt.Sprintf("missing required fields: %s", strings.Join(missing, ", ")))
			return
		}

		// The body was consumed above: put it back for the next handler.
		r.Body = io.NopCloser(bytes.NewReader(body))
		next.ServeHTTP(w, r)
	})
}

// missingFields returns the names of the fields that are empty or only spaces.
func missingFields(req dto.CreateUserRequest) []string {
	var missing []string

	if strings.TrimSpace(req.Name) == "" {
		missing = append(missing, "name")
	}
	if strings.TrimSpace(req.LastName) == "" {
		missing = append(missing, "last_name")
	}
	if strings.TrimSpace(req.Email) == "" {
		missing = append(missing, "email")
	}
	if strings.TrimSpace(req.Phone) == "" {
		missing = append(missing, "phone")
	}
	if strings.TrimSpace(req.Password) == "" {
		missing = append(missing, "password")
	}

	return missing
}
