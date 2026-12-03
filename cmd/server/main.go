package main

import (
	"log"
	"net/http"

	"github.com/fadza/articlesvc/internal/app"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	cfg := app.LoadConfig()

	db, err := app.OpenDB(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("cannot connect to postgres: %v", err)
	}
	defer db.Close()

	cache, err := app.OpenRedis(cfg.RedisURL, cfg.CacheTTL)
	if err != nil {
		log.Fatalf("cannot connect to redis: %v", err)
	}
	defer cache.Close()

	server := &app.Server{
		Store:           &app.Store{DB: db},
		Cache:           cache,
		DefaultPageSize: cfg.DefaultPageSize,
		MaxPageSize:     cfg.MaxPageSize,
	}

	log.Printf("listening on %s", cfg.HTTPAddr)
	if err := http.ListenAndServe(cfg.HTTPAddr, server.Handler()); err != nil {
		log.Fatal(err)
	}
}
