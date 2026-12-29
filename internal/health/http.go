package health

import (
	"context"
	"io"
	"net/http"
	"time"

	"github.com/Yengner/theseus/internal/agent"
)

// HTTP marks a service healthy when its URL answers with a 2xx status code.
type HTTP struct {
	URLs   map[string]string // service -> health URL
	Client *http.Client
}

var _ agent.HealthChecker = (*HTTP)(nil)

// New returns an HTTP health checker with a short per-request timeout.
func New(urls map[string]string) *HTTP {
	return &HTTP{
		URLs:   urls,
		Client: &http.Client{Timeout: 2 * time.Second},
	}
}

// Healthy makes one GET request. Any error counts as unhealthy
func (h *HTTP) Healthy(ctx context.Context, service string) bool {
	return h.Up(ctx, h.URLs[service])
}

// Up checks one address directly.
func (h *HTTP) Up(ctx context.Context, url string) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false
	}

	resp, err := h.Client.Do(req)
	if err != nil {
		return false // refused, timeout, or ctx canceled
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body) // read the body so the connection can be reused

	return resp.StatusCode >= 200 && resp.StatusCode < 300
}
