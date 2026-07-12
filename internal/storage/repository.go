package storage

import (
	"context"
	"github.com/HarshitT00/health-scheduler/internal/healthcheck"
)

// TargetRepository defines how we store and retrieve registered targets.
type TargetRepository interface {
	Save(ctx context.Context, target *healthcheck.Target) error
	GetByID(ctx context.Context, id string) (*healthcheck.Target, error)
	GetAll(ctx context.Context) ([]*healthcheck.Target, error)
	Delete(ctx context.Context, id string) error
}
