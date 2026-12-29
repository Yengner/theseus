package api

import (
	"context"
	"net/http"
	"net/url"
)

// RouterReport is what the router sees right now.
type RouterReport struct {
	NewUp    bool            `json:"new_up"`
	OldUp    bool            `json:"old_up"`
	Features []FeatureReport `json:"features"`
}

// FeatureReport is one feature's last minute on the new version.
type FeatureReport struct {
	Name   string `json:"name"`
	Shared bool   `json:"shared"`
	Visits int    `json:"visits"`
	Errors int    `json:"errors"`
	// Trouble says why a person is needed. Empty means nobody is.
	Trouble string `json:"trouble,omitempty"`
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
