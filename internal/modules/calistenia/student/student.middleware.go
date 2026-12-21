package student

import "net/http"

func RequireStudent(next http.Handler) http.Handler {
	return next
}
