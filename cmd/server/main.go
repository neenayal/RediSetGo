package main

import (
	"context"
	"log"
	"net/http"

	"github.com/neenayal/RediSetGo/internal/api"
	"github.com/neenayal/RediSetGo/internal/api/handler"
	"github.com/neenayal/RediSetGo/internal/config"
	"github.com/neenayal/RediSetGo/internal/repository"
	"github.com/neenayal/RediSetGo/internal/service"
	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()

	// 0. Load Configuration
	cfg := config.Load()

	// 1. Initialize Redis Client
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: "", // no password set
		DB:       0,  // use default DB
	})

	// Check Redis connection
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Could not connect to Redis: %v", err)
	}
	log.Println("Connected to Redis successfully")

	// 2. Initialize Layers
	repo := repository.NewRedisRepository(rdb)
	svc := service.NewRedisService(repo)
	keysHandler := handler.NewKeysHandler(svc)

	// 3. Initialize Router
	router := api.NewRouter(keysHandler)

	// 4. Start Server
	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatalf("Could not start server: %v", err)
	}
}
