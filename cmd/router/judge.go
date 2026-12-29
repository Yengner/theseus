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
func judge(feature, others counts, normal float64) (bool, string) {
	limit := normal + bigJump
	switch {
	case feature.visits < minVisits:
		return false, "not enough visits yet"
	case feature.errorRate() < limit:
		return false, "errors are close to normal"
	case others.visits >= minVisits && others.errorRate() >= limit:
		return false, "other features are failing too, so it's probably something they share"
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

// totals returns the last minute for one feature, and for all the others.
func (t *tracker) totals(feature string) (own, others counts) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for name, s := range t.recent {
		sum := &others
		if name == feature {
			sum = &own
		}
		for _, c := range s {
			sum.visits += c.visits
			sum.errors += c.errors
		}
	}
	return own, others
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
