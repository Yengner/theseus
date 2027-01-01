package main

import (
	"context"
	"log"
	"slices"
	"time"

	"github.com/Yengner/theseus/internal/api"
	"github.com/Yengner/theseus/internal/github"
)

// watchGitHub keeps telling the hub how each pull request is doing, so the dashboard can show it.
// Nothing depends on it. If GitHub is down, the router keeps working.
func (p *project) watchGitHub(ctx context.Context, client *api.Client, service string) {
	w := github.NewWatcher(p.root)
	var last []api.Change
	problem := ""
	for ctx.Err() == nil {
		report := api.Changes{Changes: last}
		changes, err := w.Changes(ctx)
		if err == nil {
			report.Changes, last = changes, changes
		} else {
			report.Problem = "Couldn't ask GitHub. Try: gh auth status"
		}
		if report.Problem != "" && report.Problem != problem && ctx.Err() == nil {
			log.Printf("the dashboard can't show pull requests: %v", err) // once, not every 30 seconds
		}
		problem = report.Problem
		if err := client.SaveChanges(ctx, service, report); err != nil && ctx.Err() == nil {
			log.Printf("couldn't tell the hub about pull requests: %v", err)
		}

		wait := 30 * time.Second
		if slices.ContainsFunc(last, busy) {
			wait = 10 * time.Second // someone is probably watching it
		}
		select {
		case <-ctx.Done():
		case <-time.After(wait):
		}
	}
}

// busy reports whether GitHub is still working on a change.
func busy(c api.Change) bool {
	return slices.ContainsFunc(c.Jobs, func(j api.Job) bool {
		return j.Status == api.RunRunning || j.Status == api.JobWaiting
	})
}
