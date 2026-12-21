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

const maxBodyBytes = 1 << 20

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

		r.Body = io.NopCloser(bytes.NewReader(body))
		next.ServeHTTP(w, r)
	})
}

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
