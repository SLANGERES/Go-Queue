package main

import (
	"log"
	"net/http"

	"github.com/SLANGERES/sqs-go/internal/api/handler"
	"github.com/SLANGERES/sqs-go/internal/api/router"
	"github.com/SLANGERES/sqs-go/internal/config"
	"github.com/SLANGERES/sqs-go/internal/queue"
)

func main() {
	cfg := config.Load()

	q := queue.NewRedis(cfg.RedisURL, cfg.RedisPassword)

	h := handler.NewHandler(q)

	r := router.NewRouter(h)

	mux := r.RegisterRoutes()

	log.Printf("Listening on %s", cfg.Port)

	log.Fatal(http.ListenAndServe(cfg.Port, mux))
}