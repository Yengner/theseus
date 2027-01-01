package main

import (
	"testing"
	"time"

	"github.com/Yengner/theseus/internal/api"
)

func TestTrafficCountsWholeMinutes(t *testing.T) {
	flow := &traffic{}
	noon := time.Date(2027, 1, 2, 12, 0, 5, 0, time.UTC)
	if flow.full(noon) != nil {
		t.Error("the first minute isn't over yet")
	}
	flow.add("new", "home", 200, noon)
	flow.add("new", "scoring", 500, noon.Add(10*time.Second))
	flow.add("old", "scoring", 200, noon.Add(20*time.Second))
	flow.add("canary", "home", 404, noon.Add(30*time.Second))
	flow.add("", "home", 503, noon.Add(40*time.Second))

	got := flow.full(noon.Add(time.Minute))
	if got == nil {
		t.Fatal("the minute is over, but there's nothing")
	}
	if !got.At.Equal(noon.Truncate(time.Minute)) {
		t.Errorf("at = %v, want the start of the minute", got.At)
	}
	one := api.Count{Visits: 1}
	if got.New != (api.Count{Visits: 2, Errors: 1}) || got.Old != one || got.Canary != one || got.Nobody != (api.Count{Visits: 1, Errors: 1}) {
		t.Errorf("by copy = %+v", got)
	}
	if got.Features["home"] != (api.Count{Visits: 3, Errors: 1}) || got.Features["scoring"] != (api.Count{Visits: 2, Errors: 1}) {
		t.Errorf("features = %+v", got.Features)
	}

	// The next minute has no visits. That has to show as zero, and the one before can't change.
	quiet := flow.full(noon.Add(2 * time.Minute))
	if quiet.New.Visits != 0 || !quiet.At.Equal(got.At.Add(time.Minute)) || got.New.Visits != 2 {
		t.Errorf("quiet = %+v, before = %+v", quiet, got)
	}
}
