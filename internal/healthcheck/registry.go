package healthcheck

import (
	"encoding/json"
	"fmt"
)

// Factory defines a function that takes raw JSON bytes and returns a configured Checker.
type Factory func(config json.RawMessage) (Checker, error)

// registry holds all our available health check strategies.
var registry = make(map[string]Factory)

// Register Strategy adds a new factory to the map.
// This is called by the individual strategy files (e.g., http_checker.go) when the app starts.
func RegisterStrategy(strategyType string, factory Factory) {
	registry[strategyType] = factory
}

// Build looks up the requested type and executes its specific factory.
func Build(strategyType string, config json.RawMessage) (Checker, error) {
	factory, exists := registry[strategyType]
	if !exists {
		return nil, fmt.Errorf("unsupported strategy type: %q", strategyType)
	}

	// Pass the raw JSON to the specific factory to handle its own parsing
	return factory(config)
}
