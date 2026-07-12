package healthcheck

import (
	"time"
)

// Status represents the binary health state of a monitored system.
type Status string

const (
	StatusHealthy   Status = "HEALTHY"
	StatusUnhealthy Status = "UNHEALTHY"
)

// Result encapsulates the outcome of a single health check execution.
type Result struct {
	TargetName string        `json:"target_name"`
	Status     Status        `json:"status"`
	Latency    time.Duration `json:"latency"`
	Timestamp  time.Time     `json:"timestamp"`
	Error      error         `json:"error,omitempty"`
}

// Target represents an application or service registered with our scheduler.
type Target struct {
	Name     string
	Interval time.Duration
	Strategy Checker
}
