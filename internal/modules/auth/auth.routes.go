package auth

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/auth/users"
	"github.com/jhonny-berdeja/calistenia-api/internal/modules/auth/middleware"
)

func Routes(pool *pgxpool.Pool) http.Handler {
	h := NewHandler(NewService(users.NewRepository(pool)))

	mux := http.NewServeMux()
	mux.HandleFunc("POST /login", h.Login)
	mux.Handle("POST /users", middleware.ValidateCreateUser(http.HandlerFunc(h.CreateUser)))
	mux.Handle("GET /users/{id}", middleware.ValidateUserID(http.HandlerFunc(h.GetUserByID)))
	return mux
}
