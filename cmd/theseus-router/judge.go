package main

import (
	"fmt"
	"sync"
)

// counts is what happened to some visits.
type counts struct {
	visits, errors int
}

func (c counts) errorRate() float64 {
	if c.visits == 0 {
		return 0
	}
	return float64(c.errors) / float64(c.visits)
}

const (
	minVisits = 20   // fewer than this proves nothing
	bigJump   = 0.10 // this far above normal is trouble
)

// judge decides whether a feature's new version looks broken, and says why.
// judge decides whether a feature looks broken, and says why. It doesn't look for the cause.
// If everything is failing, the rescuer finds out by asking both versions.
func judge(feature counts, normal float64) (bool, string) {
	switch {
	case feature.visits < minVisits:
		return false, "not enough visits yet"
	case feature.errorRate() < normal+bigJump:
		return false, "errors are close to normal"
	default:
		return true, fmt.Sprintf("%d of %d visits failed", feature.errors, feature.visits)
	}
}

const slots = 6 // six slots of 10 seconds is the last minute

// tracker counts each feature's recent visits.
type tracker struct {
	mu     sync.Mutex
	recent map[string]*[slots]counts // slot 0 is the newest
}

func newTracker() *tracker {
	return &tracker{recent: make(map[string]*[slots]counts)}
}

// add records one visit.
func (t *tracker) add(feature string, status int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	s := t.recent[feature]
	if s == nil {
		s = new([slots]counts)
		t.recent[feature] = s
	}
	s[0].visits++
	if status >= 500 {
		s[0].errors++
	}
}

// rotate starts a new slot and forgets the oldest one.
func (t *tracker) rotate() {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, s := range t.recent {
		copy(s[1:], s[:slots-1])
		s[0] = counts{}
	}
}

// total returns one feature's last minute.
func (t *tracker) total(feature string) counts {
	t.mu.Lock()
	defer t.mu.Unlock()
	var sum counts
	if s := t.recent[feature]; s != nil {
		for _, c := range s {
			sum.visits += c.visits
			sum.errors += c.errors
		}
	}
	return sum
}

// forget drops a feature's visits, so the next decision needs fresh ones.
func (t *tracker) forget(feature string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.recent, feature)
}

// forgetAll drops every visit.
func (t *tracker) forgetAll() {
	t.mu.Lock()
	defer t.mu.Unlock()
	clear(t.recent)
}
