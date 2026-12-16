package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

func httpHandler() http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok-main"})
	})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", httpHandler())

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
