package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// Version is one running copy of the app.
type Version struct {
	Commit string `json:"commit"`
	Port   int    `json:"port"`
}

// Versions says which copy is new and which is old.
type Versions struct {
	New Version `json:"new"`
	Old Version `json:"old"`
}

// Check explains what's wrong with v, or returns nil.
func (v Versions) Check() error {
	for name, one := range map[string]Version{"new": v.New, "old": v.Old} {
		if one.Commit == "" {
			return fmt.Errorf("%s needs a commit", name)
		}
		if one.Port < 1024 || one.Port > 65535 {
			return fmt.Errorf("%s has a bad port: %d", name, one.Port)
		}
	}
	if v.New.Port == v.Old.Port {
		return fmt.Errorf("new and old can't share port %d", v.New.Port)
	}
	return nil
}

// Versions returns the saved versions. Both are empty if nobody set them yet.
func (c *Client) Versions(ctx context.Context, service string) (Versions, error) {
	var v Versions
	resp, err := c.send(ctx, http.MethodGet, versionsPath(service), nil)
	if err != nil {
		return v, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return v, replyError(resp)
	}
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		return v, fmt.Errorf("read hub reply: %w", err)
	}
	return v, nil
}

// SetVersions tells the hub which copies to use.
func (c *Client) SetVersions(ctx context.Context, service string, v Versions) error {
	resp, err := c.send(ctx, http.MethodPut, versionsPath(service), v)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return replyError(resp)
	}
	return nil
}

// Ports returns every port that some app's copies use.
func (c *Client) Ports(ctx context.Context) ([]int, error) {
	resp, err := c.send(ctx, http.MethodGet, "/v1/ports", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, replyError(resp)
	}
	var ports []int
	if err := json.NewDecoder(resp.Body).Decode(&ports); err != nil {
		return nil, fmt.Errorf("read hub reply: %w", err)
	}
	return ports, nil
}

func versionsPath(service string) string {
	return "/v1/services/" + url.PathEscape(service) + "/versions"
}
