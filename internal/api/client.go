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

	"github.com/Yengner/theseus/internal/agent"
)

// Client is the agent's connection to the hub.
type Client struct {
	base string
	http *http.Client
	key  string
}

var _ agent.Hub = (*Client)(nil)

// NewClient returns a client for a hub address like "http://127.0.0.1:7070".
func NewClient(base, key string) *Client {
	client := Client{
		base: strings.TrimRight(base, "/"),
		key:  key,
		http: &http.Client{Timeout: 5 * time.Second},
	}

	return &client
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

// Deploy asks the hub to run image for service.
func (c *Client) Deploy(ctx context.Context, service, image string) error {
	path := "/v1/services/" + url.PathEscape(service) + "/desired"
	resp, err := c.send(ctx, http.MethodPut, path, Desired{Image: image})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return replyError(resp)
	}
	return nil
}

// Status returns what the hub knows about service.
func (c *Client) Status(ctx context.Context, service string) (*ServiceStatus, error) {
	resp, err := c.send(ctx, http.MethodGet, "/v1/services/"+url.PathEscape(service), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, replyError(resp)
	}
	var st ServiceStatus
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		return nil, fmt.Errorf("read hub reply: %w", err)
	}
	return &st, nil
}

func (c *Client) post(ctx context.Context, path string, body any) (*http.Response, error) {
	return c.send(ctx, http.MethodPost, path, body)
}

// send makes one request. A nil body sends none.
func (c *Client) send(ctx context.Context, method, path string, body any) (*http.Response, error) {
	var r io.Reader
	// Body exists
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		r = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.base+path, r)

	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	 // reading doesn't need it, so don't send it
	if c.key != "" && method != http.MethodGet {
		req.Header.Set("Authorization", "Bearer "+c.key)
	}
	
	return c.http.Do(req)
}

// replyError turns an unexpected reply into an error that includes its message.
func replyError(resp *http.Response) error {
	msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
	return fmt.Errorf("hub said %s: %s", resp.Status, bytes.TrimSpace(msg))
}
