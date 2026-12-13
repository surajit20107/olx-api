package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/surajit20107/olx-api/internal/config"
)

func main() {
	// Load configuration from environment variables
	cfg := config.MustLoadConfig()

	fmt.Println("Starting server...")
	mux := http.NewServeMux() // Create a new ServeMux to handle HTTP requests

	// Define a health check endpoint
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	server := &http.Server {
		Addr: ":" + cfg.Port,
		Handler: mux,
		ReadTimeout: time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout: time.Second * 60,
	}

	log.Printf("server is listening on: %s", server.Addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server Failed: %v", err)
	}
}
