package calistenia

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jhonny-berdeja/calistenia-api/internal/modules/calistenia/student"
	"github.com/jhonny-berdeja/calistenia-api/internal/modules/calistenia/teacher"
)

func Routes(pool *pgxpool.Pool, jwtSecret string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/teacher/", http.StripPrefix("/teacher", teacher.Routes(pool, jwtSecret)))
	mux.Handle("/student/", http.StripPrefix("/student", student.Routes(pool, jwtSecret)))
	return mux
}
