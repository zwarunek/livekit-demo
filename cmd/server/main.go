package main

import (
	"log"

	"livekit-backend/internal/config"
	"livekit-backend/internal/server"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	log.Printf("LiveKit Backend starting...")
	log.Printf("LiveKit URL: %s", cfg.LiveKitURL)
	log.Printf("Server Port: %s", cfg.Port)

	// Create and setup server
	srv := server.New(cfg)
	srv.SetupRoutes()

	// Start server
	log.Printf("Server listening on port %s", cfg.Port)
	if err := srv.Run(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
