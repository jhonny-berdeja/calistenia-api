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

// ValidateLogin rejects the request with 400 Bad Request unless the body is
// valid JSON and both email and password are present and not blank.
func ValidateLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, readErr := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
		if readErr != nil {
			response.Error(w, http.StatusBadRequest, "could not read request body")
			return
		}

		var req dto.LoginRequest
		if decodeErr := json.Unmarshal(body, &req); decodeErr != nil {
			response.Error(w, http.StatusBadRequest, "invalid JSON body")
			return
		}

		var missing []string
		if strings.TrimSpace(req.Email) == "" {
			missing = append(missing, "email")
		}
		if strings.TrimSpace(req.Password) == "" {
			missing = append(missing, "password")
		}
		if len(missing) > 0 {
			response.Error(w, http.StatusBadRequest, fmt.Sprintf("missing required fields: %s", strings.Join(missing, ", ")))
			return
		}

		// The body was consumed above: put it back for the next handler.
		r.Body = io.NopCloser(bytes.NewReader(body))
		next.ServeHTTP(w, r)
	})
}
