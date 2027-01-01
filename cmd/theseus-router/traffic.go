package main

import (
	"net/http"
	"sync"
	"time"

	"github.com/Yengner/theseus/internal/api"
)

// traffic counts every visit, minute by minute, for the dashboard. It never decides anything.
// The judge has its own counts, because it has to forget visits after a switch.
type traffic struct {
	mu   sync.Mutex
	now  api.Minute  // still being counted
	last *api.Minute // the newest full minute
}

// add counts one visit. Copy is "new", "old", "canary", or "" when nobody could answer.
func (t *traffic) add(copy, feature string, status int, at time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.turn(at)
	c := map[string]*api.Count{"new": &t.now.New, "old": &t.now.Old, "canary": &t.now.Canary, "": &t.now.Nobody}[copy]
	f := t.now.Features[feature]
	for _, n := range []*api.Count{c, &f} {
		n.Visits++
		if status >= http.StatusInternalServerError {
			n.Errors++
		}
	}
	t.now.Features[feature] = f
}

// full returns the newest minute that's over, or nil right after a start.
func (t *traffic) full(at time.Time) *api.Minute {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.turn(at)
	return t.last
}

// turn starts a new minute when the clock has reached one.
func (t *traffic) turn(at time.Time) {
	minute := at.UTC().Truncate(time.Minute)
	if t.now.At.Equal(minute) {
		return
	}
	if !t.now.At.IsZero() {
		done := t.now // a quiet minute counts too: zero visits isn't the same as no data
		t.last = &done
	}
	t.now = api.Minute{At: minute, Features: map[string]api.Count{}}
}

// also counts a visit for the dashboard, after doing what the router needs.
func (t *traffic) also(copy string, done func(feature string, status int)) func(string, int) {
	return func(feature string, status int) {
		done(feature, status)
		t.add(copy, feature, status, time.Now())
	}
}
