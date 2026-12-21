package main

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	_ "github.com/jhonny-berdeja/calistenia-api/docs"
	"github.com/jhonny-berdeja/calistenia-api/internal/modules/auth"
	"github.com/jhonny-berdeja/calistenia-api/internal/modules/calistenia"
)

func routes(pool *pgxpool.Pool, jwtSecret string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/swagger/", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
		httpSwagger.UIConfig(map[string]string{"requestInterceptor": bearerInterceptor}),
	))
	mux.Handle("/auth/", http.StripPrefix("/auth", auth.Routes(pool, jwtSecret)))
	mux.Handle("/calistenia/", http.StripPrefix("/calistenia", calistenia.Routes(pool, jwtSecret)))
	return mux
}

const bearerInterceptor = `(req) => {
  const auth = req.headers["Authorization"];
  if (auth && !/^Bearer /i.test(auth)) {
    req.headers["Authorization"] = "Bearer " + auth;
  }
  return req;
}`
