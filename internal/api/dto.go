package api

import "encoding/json"

// RegisterTargetRequest is the incoming payload for POST /api/targets
type RegisterTargetRequest struct {
	Name            string          `json:"name"`
	Type            string          `json:"type"` // e.g., "http"
	IntervalSeconds int             `json:"interval_seconds"`
	Config          json.RawMessage `json:"config"` // The raw bytes passed to the registry
}
