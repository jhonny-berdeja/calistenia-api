package student

import "net/http"

// RequireStudent will check that the authenticated user has the student role.
// For now it lets every request through.
func RequireStudent(next http.Handler) http.Handler {
	return next
}
