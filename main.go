package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

type Config struct {
	RedisAddr string
}

func Load() Config {
	return Config{
		RedisAddr: os.Getenv("REDIS_ADDR"),
	}
}

func handlerCheck(rdb *redis.Client) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		rdb.Incr(ctx, "visits")
		visits, err := rdb.Get(ctx, "visits").Result()
		if errors.Is(err, redis.Nil) {
			fmt.Println("Ключа нет в кэше")
		} else if err != nil {
			panic(err)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)

		rec := map[string]string{
			"status": "OK",
			"visits": visits,
		}
		json.NewEncoder(w).Encode(rec)
	})
}

func handlerVersion() http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{"version": "1.0.0"})
	})
}

func main() {
	ctx := context.Background()
	cfg := Load()

	redisAddr := cfg.RedisAddr

	if redisAddr == "" {
		redisAddr = "localhost"
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     redisAddr + ":6379",
		Password: "",
		DB:       0,
	})
	defer rdb.Close()

	if err := rdb.Ping(ctx).Err(); err != nil {
		panic(err)
	}

	if err := rdb.Set(ctx, "visits", 0, 0).Err(); err != nil {
		panic(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", handlerCheck(rdb))
	mux.HandleFunc("/api/version", handlerVersion())

	httpSrv := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Println("Сервер запускается на http://localhost:8080/api/health ...")

	if err := httpSrv.ListenAndServe(); err != nil {
		log.Fatalf("Error: start server failed: %v", err)
		return
	}

}
