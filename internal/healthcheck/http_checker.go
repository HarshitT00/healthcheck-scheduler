package healthcheck

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func init() {
	RegisterStrategy("http", NewHTTPCheckerFromJSON)
}

type HTTPConfig struct {
	URL            string `json:"url"`
	Method         string `json:"method"`
	TimeoutSeconds int    `json:"timeout_seconds"`
}

type HTTPChecker struct {
	URL     string
	Method  string
	Timeout time.Duration
	// Best practice: Reuse a single HTTP client across checks to recycle TCP connections
	client *http.Client
}

func NewHTTPCheckerFromJSON(rawConfig json.RawMessage) (Checker, error) {
	var cfg HTTPConfig
	if err := json.Unmarshal(rawConfig, &cfg); err != nil {
		return nil, fmt.Errorf("invalid http configuration: %w", err)
	}

	if cfg.TimeoutSeconds == 0 {
		cfg.TimeoutSeconds = 5 // Default 5 seconds
	}
	if cfg.Method == "" {
		cfg.Method = "GET"
	}

	return &HTTPChecker{
		URL:     cfg.URL,
		Method:  cfg.Method,
		Timeout: time.Duration(cfg.TimeoutSeconds) * time.Second,
		client: &http.Client{
			// Redundant safety: Set a hard timeout on the client itself
			Timeout: time.Duration(cfg.TimeoutSeconds) * time.Second,
		},
	}, nil
}

// Check actually performs the network request safely.
func (h *HTTPChecker) Check(ctx context.Context) Result {
	start := time.Now()

	// 1. Create a request that is bound to the parent context.
	// If the Engine cancels the context (or it times out), this request dies instantly.
	req, err := http.NewRequestWithContext(ctx, h.Method, h.URL, nil)
	if err != nil {
		return Result{
			Status:    StatusUnhealthy,
			Error:     fmt.Errorf("failed to build request: %w", err),
			Timestamp: time.Now(),
		}
	}

	// 2. Execute the request
	resp, err := h.client.Do(req)
	latency := time.Since(start)

	// 3. Handle network failures (DNS issues, timeouts, connection refused)
	if err != nil {
		return Result{
			Status:    StatusUnhealthy,
			Latency:   latency,
			Timestamp: time.Now(),
			Error:     fmt.Errorf("network error: %w", err),
		}
	}
	// Important: Always close the response body to prevent memory leaks!
	defer resp.Body.Close()

	// 4. Evaluate the HTTP Status Code (Only 200-299 is considered healthy)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Result{
			Status:    StatusUnhealthy,
			Latency:   latency,
			Timestamp: time.Now(),
			Error:     fmt.Errorf("unexpected status code: %d", resp.StatusCode),
		}
	}

	// 5. Success!
	return Result{
		Status:    StatusHealthy,
		Latency:   latency,
		Timestamp: time.Now(),
	}
}
