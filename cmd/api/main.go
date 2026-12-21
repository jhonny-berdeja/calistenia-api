package main

import (
	"context"
	"log"
	"net/http"

	"github.com/joho/godotenv"

	"github.com/jhonny-berdeja/calistenia-api/internal/common/config"
	"github.com/jhonny-berdeja/calistenia-api/internal/common/database"
)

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
