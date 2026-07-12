package scheduler

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/HarshitT00/health-scheduler/internal/healthcheck"
	"github.com/HarshitT00/health-scheduler/internal/storage"
)

// Engine is responsible for managing the concurrent execution of health checks.
type Engine struct {
	repo storage.TargetRepository
}

// NewEngine creates a new scheduler engine instance.
func NewEngine(repo storage.TargetRepository) *Engine {
	return &Engine{repo: repo}
}

// Start boots up the workers for all registered targets and blocks until the context is canceled.
func (e *Engine) Start(ctx context.Context) error {
	targets, err := e.repo.GetAll(ctx)
	if err != nil {
		return fmt.Errorf("failed to load targets: %w", err)
	}

	if len(targets) == 0 {
		log.Println("No targets registered on startup. Scheduler standing by...")
	}

	resultsCh := make(chan healthcheck.Result, 100)
	var wg sync.WaitGroup

	for _, t := range targets {
		wg.Add(1)
		go e.worker(ctx, t, resultsCh, &wg)
	}

	go e.monitor(ctx, resultsCh)

	log.Println("Scheduler engine running...")

	<-ctx.Done()
	log.Println("Shutdown signal received. Stopping scheduler...")

	wg.Wait()
	close(resultsCh)

	return nil
}

// worker runs infinitely on a ticker for a specific target.
func (e *Engine) worker(ctx context.Context, target *healthcheck.Target, results chan<- healthcheck.Result, wg *sync.WaitGroup) {
	defer wg.Done()

	// PANIC RECOVERY: If anything inside this worker crashes violently,
	// this deferred function catches it, logs it, and prevents the app from dying.
	defer func() {
		if r := recover(); r != nil {
			log.Printf("🛑 CRITICAL: Worker panicked for target %q: %v\n", target.Name, r)
			// Send a final "Unhealthy" result to the channel letting the system know this worker died
			results <- healthcheck.Result{
				TargetName: target.Name,
				Status:     healthcheck.StatusUnhealthy,
				Timestamp:  time.Now(),
				Error:      fmt.Errorf("worker panicked: %v", r),
			}
		}
	}()

	ticker := time.NewTicker(target.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			// Apply a strict timeout context to the check
			// FIXED: Removed the hardcoded HTTPChecker type assertion to make this truly generic for any strategy!
			// In the future, you can add a 'Timeout' field directly to the 'Target' struct.
			checkCtx, cancel := context.WithTimeout(ctx, 10*time.Second)

			result := target.Strategy.Check(checkCtx)
			result.TargetName = target.Name

			results <- result

			cancel()
		}
	}
}

// monitor listens on the results channel and processes them (e.g., logging or alerting).
func (e *Engine) monitor(ctx context.Context, results <-chan healthcheck.Result) {
	for {
		select {
		case <-ctx.Done():
			log.Println("Monitor shutting down...")
			return

		case res, ok := <-results:
			if !ok {
				return
			}

			if res.Status == healthcheck.StatusHealthy {
				log.Printf("✅ [HEALTHY] %s | Latency: %v\n", res.TargetName, res.Latency)
			} else {
				log.Printf("❌ [UNHEALTHY] %s | Error: %v\n", res.TargetName, res.Error)
			}
		}
	}
}
