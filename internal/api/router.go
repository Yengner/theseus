package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// AppState is the part of the hub's overview that ship needs.
type AppState struct {
	Router     RouterReport `json:"router"`
	SecondsAgo int          `json:"seconds_ago"`
	Pins       []OnOld      `json:"pins"`
}

// OnOld is a feature that's pinned to the old version.
type OnOld struct {
	Feature string `json:"feature"`
}

// RouterReport is what the router sees right now.
type RouterReport struct {
	Canary   *CanaryReport   `json:"canary,omitempty"` // only while a release is in canary
	Running  Versions        `json:"running"`          // what the router really uses
	NewUp    bool            `json:"new_up"`
	OldUp    bool            `json:"old_up"`
	Features []FeatureReport `json:"features"`
	Minute   *Minute         `json:"minute,omitempty"` // the newest full minute of traffic
}

// FeatureReport is one feature's last minute on the new version.
type FeatureReport struct {
	Name   string `json:"name"`
	Shared bool   `json:"shared"`
	Visits int    `json:"visits"`
	Errors int    `json:"errors"`
	// Trouble says why a person is needed. Empty means nobody is.
	Trouble string `json:"trouble,omitempty"`
	// Switching is true while Theseus is moving it to old.
	Switching bool `json:"switching,omitempty"`
}

// SendRouterReport saves the router's latest report in the hub.
func (c *Client) SendRouterReport(ctx context.Context, service string, r RouterReport) error {
	path := "/v1/services/" + url.PathEscape(service) + "/router"
	resp, err := c.send(ctx, http.MethodPut, path, r)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return replyError(resp)
	}
	return nil
}

// AppState asks the hub how the app is doing right now.
func (c *Client) AppState(ctx context.Context, service string) (AppState, error) {
	var as AppState
	path := "/v1/services/" + url.PathEscape(service) + "/overview"

	resp, err := c.send(ctx, http.MethodGet, path, nil)
	if err != nil {
		return as, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return as, replyError(resp)
	}

	if err := json.NewDecoder(resp.Body).Decode(&as); err != nil {
		return as, fmt.Errorf("read hub reply: %w", err)
	}

	return as, nil
}
