package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// PinChange asks the hub to pin or unpin one feature.
type PinChange struct {
	Feature string `json:"feature"`
	Pinned  bool   `json:"pinned"`
	Reason  string `json:"reason"`
}

// PinList is every feature that goes to the old version.
type PinList struct {
	Features []string `json:"features"`
}

// ChangePin pins or unpins a feature.
func (c *Client) ChangePin(ctx context.Context, service string, change PinChange) error {
	resp, err := c.send(ctx, http.MethodPut, pinsPath(service), change)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return replyError(resp)
	}
	return nil
}

// Pins returns the features that go to the old version.
func (c *Client) Pins(ctx context.Context, service string) ([]string, error) {
	resp, err := c.send(ctx, http.MethodGet, pinsPath(service), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, replyError(resp)
	}
	var list PinList
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		return nil, fmt.Errorf("read hub reply: %w", err)
	}
	return list.Features, nil
}

func pinsPath(service string) string {
	return "/v1/services/" + url.PathEscape(service) + "/pins"
}
