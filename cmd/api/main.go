package main

import (
	"context"
	"log"
	"net/http"

	"github.com/joho/godotenv"

	"github.com/jhonny-berdeja/calistenia-api/internal/common/config"
	"github.com/jhonny-berdeja/calistenia-api/internal/common/database"
)

// @title        Calistenia API
// @version      1.0
// @description  Routines for students and tools for teachers to manage them.
// @BasePath     /

// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Paste only the token returned by /auth/login. The "Bearer " prefix is added automatically.
func main() {
	if loadErr := godotenv.Load(); loadErr != nil {
		log.Printf("no .env file found, using process environment")
	}

	cfg, configErr := config.Load()
	if configErr != nil {
		log.Fatalf("load config: %v", configErr)
	}

	pool, dbErr := database.Connect(context.Background(), cfg)
	if dbErr != nil {
		log.Fatalf("connect to database: %v", dbErr)
	}
	defer pool.Close()

	log.Printf("listening on %s", cfg.HTTPAddr)
	serveErr := http.ListenAndServe(cfg.HTTPAddr, routes(pool, cfg.JWTSecret))
	log.Fatal(serveErr)
}
