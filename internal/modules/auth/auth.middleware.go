package auth

import (
	"context"
	"net/http"
	"slices"
	"strings"

	response "github.com/jhonny-berdeja/calistenia-api/internal/common/helpers"
)

// principalKey is the context key of the authenticated caller. Being an
// unexported type, no other package can read or overwrite the value by accident.
type principalKey struct{}

// PrincipalFromContext returns the caller that Authenticate stored in the request context.
func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(principalKey{}).(Principal)
	return principal, ok
}

// Authenticate rejects the request with 401 Unauthorized unless it carries a
// valid "Authorization: Bearer <token>" header. The caller is then available
// through PrincipalFromContext.
func Authenticate(jwtSecret string) func(http.Handler) http.Handler {
	secret := []byte(jwtSecret)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, found := bearerToken(r)
			if !found {
				unauthorized(w)
				return
			}

			principal, tokenErr := parseToken(secret, token)
			if tokenErr != nil {
				unauthorized(w)
				return
			}

			ctx := context.WithValue(r.Context(), principalKey{}, principal)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole rejects the request with 403 Forbidden unless the authenticated
// caller has the given role. It must run after Authenticate.
func RequireRole(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, authenticated := PrincipalFromContext(r.Context())
			if !authenticated {
				unauthorized(w)
				return
			}
			if !slices.Contains(principal.Roles, role) {
				response.Error(w, http.StatusForbidden, "forbidden")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// bearerToken extracts the token of an "Authorization: Bearer <token>" header.
func bearerToken(r *http.Request) (string, bool) {
	scheme, token, hasSpace := strings.Cut(r.Header.Get("Authorization"), " ")
	token = strings.TrimSpace(token)
	if !hasSpace || !strings.EqualFold(scheme, "Bearer") || token == "" {
		return "", false
	}

	return token, true
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	response.Error(w, http.StatusUnauthorized, "missing or invalid token")
}
