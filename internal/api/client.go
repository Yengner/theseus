package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Yengner/mini-apollo/internal/agent"
)

// Client is the agent's connection to the hub.
type Client struct {
	base string
	http *http.Client
}

var _ agent.Hub = (*Client)(nil)

// NewClient returns a client for a hub address like "http://127.0.0.1:7070".
func NewClient(base string) *Client {
	return &Client{
		base: strings.TrimRight(base, "/"),
		http: &http.Client{Timeout: 5 * time.Second},
	}
}

// Heartbeat reports what is running and returns a plan, or nil.
func (c *Client) Heartbeat(ctx context.Context, service, image string, healthy bool) (*agent.Assignment, error) {
	path := "/v1/services/" + url.PathEscape(service) + "/heartbeat"
	resp, err := c.post(ctx, path, Heartbeat{Image: image, Healthy: healthy})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, replyError(resp)
	}

	var reply HeartbeatReply
	if err := json.NewDecoder(resp.Body).Decode(&reply); err != nil {
		return nil, fmt.Errorf("read hub reply: %w", err)
	}
	if reply.Plan == nil {
		return nil, nil
	}
	return &agent.Assignment{ID: reply.Plan.ID, From: reply.Plan.From, To: reply.Plan.To}, nil
}

// Report tells the hub how a plan ended.
func (c *Client) Report(ctx context.Context, service, planID string, res agent.Result) error {
	status := StatusFailed
	switch res.Status {
	case agent.Succeeded:
		status = StatusSucceeded
	case agent.RolledBack:
		status = StatusRolledBack
	}

	path := "/v1/services/" + url.PathEscape(service) + "/plans/" + url.PathEscape(planID) + "/result"
	resp, err := c.post(ctx, path, Result{Status: status, Reason: res.Reason})
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusNoContent, http.StatusConflict: // conflict: already closed, stop resending
		return nil
	default:
		return replyError(resp)
	}
}

func (c *Client) post(ctx context.Context, path string, body any) (*http.Response, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+path, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return c.http.Do(req)
}

// replyError turns an unexpected reply into an error that includes its message.
func replyError(resp *http.Response) error {
	msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
	return fmt.Errorf("hub said %s: %s", resp.Status, bytes.TrimSpace(msg))
}
