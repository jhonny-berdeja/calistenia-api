package teacher

import "net/http"

// RequireTeacher will check that the authenticated user has the teacher role.
// For now it lets every request through.
func RequireTeacher(next http.Handler) http.Handler {
	return next
}
