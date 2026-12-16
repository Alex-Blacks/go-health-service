package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

func handlerCheck() http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok-feature"})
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
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", handlerCheck())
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
