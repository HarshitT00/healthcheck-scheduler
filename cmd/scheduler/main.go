package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/HarshitT00/health-scheduler/internal/api"
	"github.com/HarshitT00/health-scheduler/internal/healthcheck"
	"github.com/HarshitT00/health-scheduler/internal/scheduler"
	"github.com/HarshitT00/health-scheduler/internal/storage"
)

func main() {
	// Create a master context that we can cancel to trigger a graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 1. Initialize Storage
	repo := storage.NewInMemory()

	// Let's seed the in-memory DB with one target manually so the engine has something to do on startup!
	// (Since our engine currently only loads targets from the DB at boot).
	seedTarget(ctx, repo)

	// 2. Initialize and Start the Scheduler Engine in the background
	engine := scheduler.NewEngine(repo)
	go func() {
		if err := engine.Start(ctx); err != nil {
			log.Printf("Scheduler engine error: %v", err)
		}
	}()

	// 3. Initialize and Start the HTTP API
	targetHandler := api.NewTargetHandler(repo)
	mux := http.NewServeMux()
	mux.HandleFunc("/api/targets", targetHandler.Register)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		fmt.Println("Health Scheduler API is running on port :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// 4. Wait for an OS interrupt signal (Ctrl+C)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("\nShutting down gracefully...")

	// Cancel the context to stop the scheduler engine
	cancel()

	// Give the HTTP server 5 seconds to finish active requests
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	server.Shutdown(shutdownCtx)

	fmt.Println("Shutdown complete.")
}

// seedTarget creates a dummy HTTP target on startup so you can watch the scheduler work immediately.
func seedTarget(ctx context.Context, repo storage.TargetRepository) {
	reqBody := []byte(`{"url":"https://google.com","method":"GET","timeout_seconds":5}`)

	// Use our Registry to build the strategy
	strategy, _ := healthcheck.Build("http", reqBody)

	target := &healthcheck.Target{
		Name:     "Google Ping",
		Interval: 3 * time.Second,
		Strategy: strategy,
	}
	repo.Save(ctx, target)
}
