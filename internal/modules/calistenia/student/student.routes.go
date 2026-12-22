package student

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/calistenia/users_routines"
	"github.com/jhonny-berdeja/calistenia-api/internal/modules/auth"
)

func Routes(pool *pgxpool.Pool, jwtSecret string) http.Handler {
	h := NewHandler(NewService(users_routines.NewRepository(pool)))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /routines", h.GetRoutines)

	return auth.Authenticate(jwtSecret)(auth.RequireRole(auth.RoleStudent)(mux))
}
