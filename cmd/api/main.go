package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/surajit20107/olx-api/internal/config"
	"github.com/surajit20107/olx-api/internal/handlers"
)

func main() {
	// Load configuration from environment variables
	cfg := config.MustLoadConfig()

	fmt.Println("Starting server...")
	mux := http.NewServeMux() // Create a new ServeMux to handle HTTP requests

	// Define a health check endpoint
	mux.HandleFunc("GET /healthz", handlers.HealthHandler)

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
