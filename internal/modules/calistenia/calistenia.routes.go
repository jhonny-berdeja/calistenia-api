package calistenia

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jhonny-berdeja/calistenia-api/internal/modules/calistenia/student"
	"github.com/jhonny-berdeja/calistenia-api/internal/modules/calistenia/teacher"
)

func Routes(pool *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/teacher/", http.StripPrefix("/teacher", teacher.Routes(pool)))
	mux.Handle("/student/", http.StripPrefix("/student", student.Routes()))
	return mux
}
