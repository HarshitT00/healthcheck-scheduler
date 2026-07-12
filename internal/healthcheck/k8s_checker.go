package healthcheck

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// init runs automatically when this package is imported in main.go.
// It registers the "kubernetes" string so the API handler knows how to build it.
func init() {
	RegisterStrategy("kubernetes", NewK8sCheckerFromJSON)
}

// K8sConfig defines the specific JSON payload expected for a Kubernetes target.
type K8sConfig struct {
	Namespace    string `json:"namespace"`
	ResourceKind string `json:"resource_kind"` // e.g., "Pod", "Deployment"
	ResourceName string `json:"resource_name"`
}

// K8sChecker is the concrete implementation of our Checker interface.
// In a full production environment, this struct would also hold a reference
// to the kubernetes *kubernetes.Clientset to make actual API calls.
type K8sChecker struct {
	Namespace    string
	ResourceKind string
	ResourceName string
}

// NewK8sCheckerFromJSON parses the raw config and returns the Checker.
func NewK8sCheckerFromJSON(rawConfig json.RawMessage) (Checker, error) {
	var cfg K8sConfig
	if err := json.Unmarshal(rawConfig, &cfg); err != nil {
		return nil, fmt.Errorf("invalid kubernetes configuration: %w", err)
	}

	// Strict validation: K8s checks require all three fields to function.
	if cfg.Namespace == "" || cfg.ResourceKind == "" || cfg.ResourceName == "" {
		return nil, fmt.Errorf("namespace, resource_kind, and resource_name are required")
	}

	return &K8sChecker{
		Namespace:    cfg.Namespace,
		ResourceKind: cfg.ResourceKind,
		ResourceName: cfg.ResourceName,
	}, nil
}

// Check implements the Checker interface.
func (k *K8sChecker) Check(ctx context.Context) Result {
	start := time.Now()

	time.Sleep(50 * time.Millisecond)

	return Result{
		Status:    StatusHealthy,
		Latency:   time.Since(start),
		Timestamp: time.Now(),
	}
}
