package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/HarshitT00/health-scheduler/internal/healthcheck"
	"github.com/HarshitT00/health-scheduler/internal/storage"
)

// TargetHandler groups our HTTP endpoints and injects dependencies.
type TargetHandler struct {
	repo storage.TargetRepository
}

func NewTargetHandler(repo storage.TargetRepository) *TargetHandler {
	return &TargetHandler{repo: repo}
}

// Register handles POST requests to create a new health check target.
func (h *TargetHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Decode the outer shell of the request
	var req RegisterTargetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	// 2. Validate top-level fields
	if req.Name == "" || req.Type == "" || req.IntervalSeconds <= 0 {
		http.Error(w, "Missing required fields: name, type, or interval_seconds", http.StatusBadRequest)
		return
	}

	// 3. Initialize the core Target model
	target := &healthcheck.Target{
		Name:     req.Name,
		Interval: time.Duration(req.IntervalSeconds) * time.Second,
	}

	// 4. The Magic: Ask the registry to build the strategy for us
	strategy, err := healthcheck.Build(req.Type, req.Config)
	if err != nil {
		// This will catch unsupported types OR invalid configs for supported types
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	target.Strategy = strategy

	// 5. Save to the Repository
	if err := h.repo.Save(r.Context(), target); err != nil {
		http.Error(w, "Failed to save target", http.StatusInternalServerError)
		return
	}

	// 6. Return Success
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Target registered successfully",
		"id":      target.Name,
	})
}
