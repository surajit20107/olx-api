package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/surajit20107/olx-api/internal/config"
	"github.com/surajit20107/olx-api/internal/db"
	"github.com/surajit20107/olx-api/internal/handlers"
)

func main() {
	// Load configuration from environment variables
	cfg := config.MustLoadConfig()

	db, err := db.ConnectDatabase(cfg.DatabaseUrl)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level: slog.LevelInfo,
	}))

	fmt.Println(("Database connected successfully..."))
	fmt.Println(("Starting olx server..."))

	// Create a new ListingsHandler with the database connection
	listingHandler := handlers.NewListingsHandler(db, logger)

	// Create a new ServeMux to handle HTTP requests
	mux := http.NewServeMux()

	// api endpoints
	mux.HandleFunc("GET /healthz", handlers.HealthHandler)
	mux.HandleFunc("GET /listings", listingHandler.List)
	mux.HandleFunc("DELETE /listings/{id}", listingHandler.Delete)

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}

	log.Printf("server is listening on: %s", server.Addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server Failed: %v", err)
	}
}
