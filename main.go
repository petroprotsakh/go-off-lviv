package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("Starting off-lviv - Electricity Outage Schedule Service")

	metrics := NewMetrics()

	fetcher := NewScheduleFetcher(metrics)
	fetcher.Start()
	defer fetcher.Stop()

	server, err := NewServer(fetcher, metrics)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	// Set up HTTP routes with logging middleware
	mux := http.NewServeMux()
	mux.HandleFunc("/", LoggingMiddleware(metrics, server.HandleIndex))
	mux.HandleFunc("/api/schedule", LoggingMiddleware(metrics, server.HandleAPI))
	mux.HandleFunc("/health", LoggingMiddleware(metrics, server.HandleHealth))
	mux.HandleFunc("/favicon.ico", server.HandleFavicon)
	mux.HandleFunc("/robots.txt", server.HandleRobotsTxt)
	mux.HandleFunc("/metrics", server.HandleMetrics)
	mux.HandleFunc("/metrics/requests", server.HandleRecentRequests)

	port := os.Getenv("OFF_PORT")
	if port == "" {
		port = "8080"
	}

	// HTTP server with timeouts
	httpServer := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Server starting on http://localhost:%s", port)
		log.Printf("  Web UI:     http://localhost:%s/", port)
		log.Printf("  JSON API:   http://localhost:%s/api/schedule", port)
		log.Printf("  Health:     http://localhost:%s/health", port)
		log.Printf("  Metrics:    http://localhost:%s/metrics", port)

		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Set up a graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Wait for the interrupt signal
	<-sigChan
	log.Println("Shutting down...")

	// Shutdown context with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	// Shutdown HTTP server
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
	}

	log.Println("Server stopped")
}
