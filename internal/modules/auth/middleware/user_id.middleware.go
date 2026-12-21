package middleware

import (
	"net/http"
	"strconv"

	response "github.com/jhonny-berdeja/calistenia-api/internal/common/helpers"
)

// ValidateUserID rejects the request with 400 Bad Request unless the {id}
// path value is a positive integer.
func ValidateUserID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, parseErr := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if parseErr != nil || id <= 0 {
			response.Error(w, http.StatusBadRequest, "invalid user id")
			return
		}

		next.ServeHTTP(w, r)
	})
}
