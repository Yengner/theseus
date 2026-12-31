package main

import (
	"context"
	"crypto/rand"
	"hash/fnv"
	"log"
	"maps"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/Yengner/theseus/internal/api"
	"github.com/Yengner/theseus/internal/health"
)

// visitorCookie holds a random number, so a visitor stays on one copy. It says nothing about them.
const visitorCookie = "theseus_visitor"

// canary sends some visitors to a third copy, and counts how it does.
type canary struct {
	app *version
	hc  *health.HTTP

	mu    sync.Mutex
	now   api.Canary        // empty when there's none
	seen  map[string]counts // since the share last changed
	heard time.Time         // when the hub last confirmed it
}

func newCanary(hc *health.HTTP) *canary {
	return &canary{app: newVersion("canary"), hc: hc}
}

// use switches to next, which is empty when the canary is over.
func (c *canary) use(ctx context.Context, next api.Canary) {
	c.mu.Lock()
	last := c.now
	c.heard = time.Now()
	c.mu.Unlock()
	if next.Port != 0 {
		c.app.move(next.Port)
		c.app.check(ctx, c.hc) // before anyone is sent there
	}
	if next == last {
		return
	}
	c.mu.Lock()
	c.now, c.seen = next, map[string]counts{}
	c.mu.Unlock()
	if next.Share == 0 {
		log.Printf("canary %s is over", last.Commit)
	} else {
		log.Printf("canary %s gets %d%% of visitors", next.Commit, next.Share)
	}
}

// watch follows the hub. If the hub goes quiet, nobody can stop a bad canary, so it ends here.
func (c *canary) watch(ctx context.Context, hub *api.Client, service string) {
	for range time.Tick(time.Second) {
		next, err := hub.Canary(ctx, service)
		if err == nil {
			c.use(ctx, next)
			continue
		}
		c.mu.Lock()
		lost := c.now.Share > 0 && time.Since(c.heard) > 10*time.Second
		c.mu.Unlock()
		if lost {
			c.use(ctx, api.Canary{})
		}
	}
}

// takes reports whether this visitor gets the canary.
func (c *canary) takes(w http.ResponseWriter, r *http.Request) bool {
	c.mu.Lock()
	now := c.now
	c.mu.Unlock()
	if now.Share == 0 || !c.app.up.Load() {
		return false
	}
	var id string
	if cookie, err := r.Cookie(visitorCookie); err == nil {
		id = cookie.Value
	} else {
		id = rand.Text()
		http.SetCookie(w, &http.Cookie{
			Name: visitorCookie, Value: id, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode,
		})
	}
	return bucket(id, now.Commit) < now.Share
}

// bucket gives a visitor a number from 0 to 99. It's always the same for one release, so
// a bigger share only adds people. Another release shuffles them, so it isn't always the
// same people who go first.
func bucket(id, commit string) int {
	h := fnv.New32a()
	h.Write([]byte(id + commit))
	return int(h.Sum32() % 100)
}

// add counts one visit.
func (c *canary) add(feature string, status int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.seen == nil {
		return
	}
	n := c.seen[feature]
	n.visits++
	if status >= 500 {
		n.errors++
	}
	c.seen[feature] = n
}

// report describes the canary for the hub, or returns nil when there's none.
func (c *canary) report() *api.CanaryReport {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.now.Share == 0 {
		return nil
	}
	r := &api.CanaryReport{Canary: c.now, Up: c.app.up.Load(), Features: []api.FeatureReport{}}
	for _, name := range slices.Sorted(maps.Keys(c.seen)) {
		r.Features = append(r.Features, api.FeatureReport{Name: name, Visits: c.seen[name].visits, Errors: c.seen[name].errors})
	}
	return r
}
