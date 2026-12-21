package main

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jhonny-berdeja/calistenia-api/internal/modules/auth"
	"github.com/jhonny-berdeja/calistenia-api/internal/modules/calistenia"
)

// routes mounts every module under its own prefix.
func routes(pool *pgxpool.Pool, jwtSecret string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/auth/", http.StripPrefix("/auth", auth.Routes(pool, jwtSecret)))
	mux.Handle("/calistenia/", http.StripPrefix("/calistenia", calistenia.Routes(pool, jwtSecret)))
	return mux
}
