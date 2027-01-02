// Package github asks GitHub whether a commit is safe to ship.
package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"strings"
	"time"
)

const (
	waitToStart  = time.Minute      // GitHub needs a moment before a check shows up
	waitToFinish = 15 * time.Minute // the longest our check may take
)

var askEvery = 5 * time.Second // tests make this shorter

// errNotFound means GitHub doesn't know what we asked about.
var errNotFound = errors.New("not found on GitHub")

// run is one time that GitHub ran a check.
type run struct {
	Status     string `json:"status"`     // "completed" when it's done
	Conclusion string `json:"conclusion"` // "success", "failure", and so on
	URL        string `json:"html_url"`
}

// OnBranch returns an error unless GitHub's copy of branch contains commit.
func OnBranch(ctx context.Context, dir, commit, branch string) error {
	var reply struct {
		Status string `json:"status"`
	}
	err := ask(ctx, dir, "compare/"+url.PathEscape(branch)+"..."+commit, &reply)
	if errors.Is(err, errNotFound) {
		return fmt.Errorf("GitHub doesn't have commit %s or branch %s. Push and merge it first", commit, branch)
	}
	if err != nil {
		return err
	}
	// "behind" means branch has this commit and newer ones too.
	if reply.Status != "identical" && reply.Status != "behind" {
		return fmt.Errorf("%s isn't on GitHub's %s. Merge it first", commit, branch)
	}
	return nil
}

// FileOnMain reads a file from the repo's main branch on GitHub, not from this computer.
func FileOnMain(ctx context.Context, dir, file string) ([]byte, error) {
	var reply struct {
		Content []byte `json:"content"` // GitHub sends base64, and Go turns it back into text
	}
	err := ask(ctx, dir, "contents/"+file, &reply) // without a branch, GitHub uses the main one
	if errors.Is(err, errNotFound) {
		return nil, fmt.Errorf("there's no %s on GitHub's main branch. Merge it first", file)
	}
	return reply.Content, err
}

// WaitForCheck waits until check finishes on commit. It returns an error unless it passed.
func WaitForCheck(ctx context.Context, dir, commit, check string) error {
	ctx, cancel := context.WithTimeout(ctx, waitToFinish)
	defer cancel()
	start := time.Now()
	for {
		r, err := latestRun(ctx, dir, commit, check)
		waited := time.Since(start)
		switch {
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			return fmt.Errorf("%s is still running on %s. Try again later", check, commit)
		case ctx.Err() != nil:
			return ctx.Err()
		case err != nil:
			return err
		case r == nil && waited > waitToStart:
			return fmt.Errorf("GitHub never ran a check called %q on %s", check, commit)
		case r != nil && r.Status == "completed" && r.Conclusion == "success":
			return nil
		case r != nil && r.Status == "completed":
			return fmt.Errorf("%s ended with %s on %s. See %s", check, r.Conclusion, commit, r.URL)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(askEvery):
		}
	}
}

// latestRun returns nil if the check hasn't started yet.
func latestRun(ctx context.Context, dir, commit, check string) (*run, error) {
	var reply struct {
		Runs  []run `json:"check_runs"`
		Total int   `json:"total_count"`
	}
	path := "commits/" + commit + "/check-runs?filter=latest&per_page=100&check_name=" + url.QueryEscape(check)
	if err := ask(ctx, dir, path, &reply); err != nil {
		return nil, err
	}
	if reply.Total > len(reply.Runs) {
		return nil, fmt.Errorf("GitHub returned only %d of %d matching checks", len(reply.Runs), reply.Total)
	}
	if len(reply.Runs) == 0 {
		return nil, nil
	}
	for _, r := range reply.Runs { // two jobs can share a name, so one bad run is enough to stop
		if r.Status != "completed" || r.Conclusion != "success" {
			return &r, nil
		}
	}
	return &reply.Runs[0], nil
}

// ask uses GitHub's own gh program, so Theseus never touches your GitHub password.
func ask(ctx context.Context, dir, path string, reply any) error {
	// gh fills in {owner} and {repo} from the folder it runs in.
	cmd := exec.CommandContext(ctx, "gh", "api", "repos/{owner}/{repo}/"+path)
	cmd.Dir = dir
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		if strings.Contains(errOut.String(), "HTTP 404") || strings.Contains(errOut.String(), "HTTP 422") {
			return errNotFound
		}
		return fmt.Errorf("couldn't ask GitHub, so it's not safe to ship: %w: %s", err, strings.TrimSpace(errOut.String()))
	}
	return json.Unmarshal(out.Bytes(), reply)
}
