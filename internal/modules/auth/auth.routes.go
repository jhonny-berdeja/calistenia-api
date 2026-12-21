package auth

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/auth/roles"
	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/auth/users"
	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/auth/users_roles"
	"github.com/jhonny-berdeja/calistenia-api/internal/modules/auth/middleware"
)

func Routes(pool *pgxpool.Pool, jwtSecret string) http.Handler {
	service := NewService(
		users.NewRepository(pool),
		roles.NewRepository(pool),
		users_roles.NewRepository(pool),
		jwtSecret,
	)
	h := NewHandler(service)

	mux := http.NewServeMux()
	mux.Handle("POST /login", middleware.ValidateLogin(http.HandlerFunc(h.Login)))
	mux.Handle("POST /users", middleware.ValidateCreateUser(http.HandlerFunc(h.CreateUser)))
	mux.Handle("GET /users/{id}", middleware.ValidateUserID(http.HandlerFunc(h.GetUserByID)))
	return mux
}
