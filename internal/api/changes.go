package api

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

// More ways a job on GitHub can be going. It also uses RunRunning, RunPassed, RunFailed and RunStopped.
const (
	JobWaiting = "waiting" // it hasn't started
	JobSkipped = "skipped" // this change doesn't need it
)

// Where a job belongs. PROD isn't here, because that part is a Run.
const (
	StageDev = "dev"
	StageUAT = "uat"
)

// Change is one pull request, and how far it got on GitHub.
type Change struct {
	Number   int       `json:"number"`
	Title    string    `json:"title"`
	Branch   string    `json:"branch"`
	Author   string    `json:"author"`
	URL      string    `json:"url"`
	Commit   string    `json:"commit"`           // the newest one on its branch
	Merged   string    `json:"merged,omitempty"` // the commit it became on main
	MergedAt time.Time `json:"merged_at"`        // zero until someone merges it
	Open     bool      `json:"open"`
	Updated  time.Time `json:"updated"`
	Lane     string    `json:"lane,omitempty"` // empty until GitHub picks one
	Why      []string  `json:"why"`            // a line for each file, strictest first
	Jobs     []Job     `json:"jobs"`
}

// Job is one check that GitHub ran.
type Job struct {
	Name     string    `json:"name"`
	Stage    string    `json:"stage"`
	Status   string    `json:"status"`
	Started  time.Time `json:"started"`
	Finished time.Time `json:"finished"` // zero while it's running
	URL      string    `json:"url"`
	Steps    []Step    `json:"steps"`
}

// Changes is what Theseus last heard from GitHub.
type Changes struct {
	Changes    []Change `json:"changes"`           // the one that moved last is first
	Problem    string   `json:"problem,omitempty"` // why the list may be out of date
	SecondsAgo int      `json:"seconds_ago"`       // since GitHub was last asked
}

// SaveChanges replaces what the hub knows about an app's pull requests.
func (c *Client) SaveChanges(ctx context.Context, service string, changes Changes) error {
	resp, err := c.send(ctx, http.MethodPut, "/v1/services/"+url.PathEscape(service)+"/changes", changes)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return replyError(resp)
	}
	return nil
}
