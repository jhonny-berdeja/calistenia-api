package middleware

import (
	"net/http"
	"strconv"

	response "github.com/jhonny-berdeja/calistenia-api/internal/common/helpers"
)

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
