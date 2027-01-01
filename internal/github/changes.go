package github

import (
	"cmp"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Yengner/theseus/internal/api"
)

// Watcher reads pull requests and their checks. It only reads, and never changes anything on GitHub.
type Watcher struct {
	dir  string
	done map[string]finished // runs that are over, so we ask about them once
}

// finished is what one run said.
type finished struct {
	jobs []api.Job
	lane string
	why  []string
}

// NewWatcher watches the GitHub repo that dir belongs to.
func NewWatcher(dir string) *Watcher {
	return &Watcher{dir: dir, done: map[string]finished{}}
}

// Changes returns the pull requests that moved last, newest first.
func (w *Watcher) Changes(ctx context.Context) ([]api.Change, error) {
	var pulls []struct {
		Number int
		Title  string
		State  string
		URL    string    `json:"html_url"`
		Merge  string    `json:"merge_commit_sha"`
		Merged time.Time `json:"merged_at"` // null stays zero
		Update time.Time `json:"updated_at"`
		User   struct{ Login string }
		Head   struct{ Ref, SHA string }
	}
	if err := ask(ctx, w.dir, "pulls?state=all&sort=updated&direction=desc&per_page=15", &pulls); err != nil {
		return nil, err
	}
	var runs struct {
		List []struct {
			ID       int64
			Attempt  int64  `json:"run_attempt"`
			Workflow int64  `json:"workflow_id"`
			SHA      string `json:"head_sha"`
			Status   string
		} `json:"workflow_runs"`
	}
	if err := ask(ctx, w.dir, "actions/runs?event=pull_request&per_page=50", &runs); err != nil {
		return nil, err
	}

	keep := map[string]finished{}
	changes := []api.Change{}
	for _, p := range pulls {
		c := api.Change{
			Number: p.Number, Title: p.Title, Branch: p.Head.Ref, Author: p.User.Login, URL: p.URL,
			Commit: p.Head.SHA, Open: p.State == "open", Updated: p.Update, Why: []string{}, Jobs: []api.Job{},
		}
		if !p.Merged.IsZero() {
			c.Merged, c.MergedAt = p.Merge, p.Merged
		}
		seen := map[int64]bool{} // GitHub lists the newest run of each workflow first
		for _, r := range runs.List {
			if r.SHA != p.Head.SHA || seen[r.Workflow] {
				continue
			}
			seen[r.Workflow] = true
			id := fmt.Sprintf("%d/%d", r.ID, r.Attempt)
			f, ok := w.done[id]
			if !ok {
				var err error
				if f, err = w.read(ctx, r.ID); err != nil {
					return nil, err
				}
			}
			if r.Status == "completed" {
				keep[id] = f
			}
			c.Jobs = append(c.Jobs, f.jobs...)
			c.Lane, c.Why = cmp.Or(f.lane, c.Lane), append(c.Why, f.why...)
		}
		changes = append(changes, c)
	}
	w.done = keep // forget the ones that fell off the list
	return changes, nil
}

// read asks for one run's jobs, their steps, and the lane that was picked.
func (w *Watcher) read(ctx context.Context, run int64) (finished, error) {
	type part struct {
		Name       string
		Status     string
		Conclusion string
		Started    time.Time `json:"started_at"`
		Finished   time.Time `json:"completed_at"`
	}
	var reply struct {
		Jobs []struct {
			part
			ID    int64
			URL   string `json:"html_url"`
			Steps []part
		}
	}
	f := finished{}
	if err := ask(ctx, w.dir, fmt.Sprintf("actions/runs/%d/jobs?per_page=100", run), &reply); err != nil {
		return f, err
	}
	for _, j := range reply.Jobs {
		job := api.Job{
			Name: j.Name, Stage: api.StageDev, Status: word(j.Status, j.Conclusion),
			Started: j.Started, Finished: j.Finished, URL: j.URL, Steps: []api.Step{},
		}
		if j.Name == "uat" {
			job.Stage = api.StageUAT
		}
		for _, s := range j.Steps {
			status := word(s.Status, s.Conclusion)
			if status != api.RunFailed && housekeeping(s.Name) {
				continue
			}
			job.Steps = append(job.Steps, api.Step{
				Name: s.Name, Status: status, Started: s.Started, Finished: s.Finished,
			})
		}
		f.jobs = append(f.jobs, job)

		if j.Name == "lane" && job.Status == api.RunPassed {
			var notes []struct{ Title, Message string }
			if err := ask(ctx, w.dir, fmt.Sprintf("check-runs/%d/annotations", j.ID), &notes); err != nil {
				return f, err
			}
			for _, n := range notes {
				if n.Title == "Lane" { // the first line is the lane, like "theseus lane" prints it
					lines := strings.Split(strings.TrimSpace(n.Message), "\n")
					f.lane, f.why = strings.TrimSpace(lines[0]), lines[1:]
				}
			}
		}
	}
	return f, nil
}

// housekeeping is what GitHub does around the real work. Nobody needs to see it, unless it fails.
func housekeeping(step string) bool {
	switch step {
	case "Set up job", "Complete job", "Initialize containers", "Stop containers":
		return true
	}
	return strings.HasPrefix(step, "Post ") || strings.HasPrefix(step, "Run actions/")
}

// word turns GitHub's two words into one of ours.
func word(status, conclusion string) string {
	switch {
	case status == "in_progress":
		return api.RunRunning
	case status != "completed":
		return api.JobWaiting
	case conclusion == "success", conclusion == "neutral":
		return api.RunPassed
	case conclusion == "skipped":
		return api.JobSkipped
	case conclusion == "cancelled":
		return api.RunStopped
	}
	return api.RunFailed
}
