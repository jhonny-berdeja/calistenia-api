package auth

import "net/http"

// Authenticate will validate the session or token of the caller.
// For now it lets every request through.
func Authenticate(next http.Handler) http.Handler {
	return next
}
