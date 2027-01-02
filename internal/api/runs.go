package api

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

// How a run, or one of its steps, is going.
const (
	RunRunning = "running"
	RunPassed  = "passed"  // steps only
	RunShipped = "shipped" // runs only: visitors are on the new copy
	RunBlocked = "blocked" // runs only: GitHub said no, so nothing was built
	RunFailed  = "failed"
	RunStopped = "stopped" // someone pressed Ctrl+C, or the program died
)

// Run is one try at shipping a commit.
type Run struct {
	ID       string    `json:"id"` // starts with the time, so sorting by ID is sorting by time
	Commit   string    `json:"commit"`
	Title    string    `json:"title"` // the commit's message
	Status   string    `json:"status"`
	Started  time.Time `json:"started"`
	Finished time.Time `json:"finished"` // zero while it's running
	Steps    []Step    `json:"steps"`

	Unchecked string `json:"unchecked,omitempty"` // why a person shipped it without asking GitHub
}

// Step is one station the commit went through.
type Step struct {
	Name     string    `json:"name"`
	Status   string    `json:"status"`
	Started  time.Time `json:"started"`
	Finished time.Time `json:"finished"`
	Output   string    `json:"output,omitempty"`
}

// SaveRun saves the whole run. Saving the same run again replaces it, so retrying is safe.
func (c *Client) SaveRun(ctx context.Context, service string, run Run) error {
	path := "/v1/services/" + url.PathEscape(service) + "/runs/" + url.PathEscape(run.ID)
	resp, err := c.send(ctx, http.MethodPut, path, run)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return replyError(resp)
	}
	return nil
}
