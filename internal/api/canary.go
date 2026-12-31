package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

// Canary is a new copy that only some visitors get.
type Canary struct {
	Version
	Share int `json:"share"` // how many of 100 visitors get it, 0 when there's no canary
}

// Check explains what's wrong with c, or returns nil.
func (c Canary) Check() error {
	switch {
	case c.Commit == "":
		return errors.New("a canary needs a commit")
	case c.Port < 1024 || c.Port > 65535:
		return fmt.Errorf("the canary has a bad port: %d", c.Port)
	case c.Share < 1 || c.Share > 99:
		return fmt.Errorf("a canary can't get %d%% of visitors", c.Share)
	}
	return nil
}

// CanaryReport is what the router saw since the share last changed.
type CanaryReport struct {
	Canary
	Up       bool            `json:"up"`
	Features []FeatureReport `json:"features"`
}

// Canary returns the canary, or an empty one if there is none.
func (c *Client) Canary(ctx context.Context, service string) (Canary, error) {
	var v Canary
	resp, err := c.send(ctx, http.MethodGet, canaryPath(service), nil)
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

// KeepCanary starts, changes or renews a canary. Stop calling it and the canary ends.
func (c *Client) KeepCanary(ctx context.Context, service string, v Canary) error {
	return c.changeCanary(ctx, http.MethodPut, service, v)
}

// EndCanary sends everyone back.
func (c *Client) EndCanary(ctx context.Context, service string) error {
	return c.changeCanary(ctx, http.MethodDelete, service, nil)
}

func (c *Client) changeCanary(ctx context.Context, method, service string, body any) error {
	resp, err := c.send(ctx, method, canaryPath(service), body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return replyError(resp)
	}
	return nil
}

func canaryPath(service string) string {
	return "/v1/services/" + url.PathEscape(service) + "/canary"
}
