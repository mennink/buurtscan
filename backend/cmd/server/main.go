package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/mennink/buurtscan/internal/api/handlers"
	"github.com/mennink/buurtscan/internal/config"
	"github.com/mennink/buurtscan/internal/data"
)

func main() {
	// Load environment variables
	_ = godotenv.Load()

	// Load config
	cfg := config.Load()

	// Initialize database
	db, err := data.InitDB(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Create handlers
	h := handlers.New(db)

	// Set up routes
	mux := http.NewServeMux()

	// Public routes
	mux.HandleFunc("GET /", h.HandleHome)
	mux.HandleFunc("GET /api/addresses", h.HandleAddressSearch)
	mux.HandleFunc("GET /api/neighborhood/{postcode}", h.HandleNeighborhood)
	mux.HandleFunc("GET /api/energy/{bagid}", h.HandleEnergyLabel)

	// Serve static files
	fs := http.FileServer(http.Dir("../frontend/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := fmt.Sprintf(":%s", port)
	log.Printf("Starting server on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
