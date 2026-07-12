package storage

import (
	"context"
	"fmt"
	"sync"

	"github.com/HarshitT00/health-scheduler/internal/healthcheck"
)

// InMemoryRepo implements TargetRepository using a map.
type InMemoryRepo struct {
	mu      sync.RWMutex
	targets map[string]*healthcheck.Target
}

// NewInMemory creates a ready-to-use in-memory repository.
func NewInMemory() *InMemoryRepo {
	return &InMemoryRepo{
		targets: make(map[string]*healthcheck.Target),
	}
}

func (r *InMemoryRepo) Save(ctx context.Context, target *healthcheck.Target) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.targets[target.Name] = target
	return nil
}

func (r *InMemoryRepo) GetByID(ctx context.Context, id string) (*healthcheck.Target, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	target, exists := r.targets[id]
	if !exists {
		return nil, fmt.Errorf("target not found")
	}
	return target, nil
}

func (r *InMemoryRepo) GetAll(ctx context.Context) ([]*healthcheck.Target, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var all []*healthcheck.Target
	for _, t := range r.targets {
		all = append(all, t)
	}
	return all, nil
}

func (r *InMemoryRepo) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.targets, id)
	return nil
}
