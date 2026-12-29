package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/Yengner/theseus/internal/api"
	"github.com/Yengner/theseus/internal/health"
)

// before is where the versions run until someone tells the hub otherwise.
var before = api.Versions{
	New: api.Version{Commit: "unknown", Port: 3001},
	Old: api.Version{Commit: "unknown", Port: 3002},
}

// running keeps the router pointed at the right two copies.
type running struct {
	newApp, oldApp *version
	hc             *health.HTTP
	file           string // the last versions we used, kept for restarts
	moved          func() // called after a change
	current        atomic.Pointer[api.Versions]
	saved          api.Versions // last pair written by the refresh loop
}

// use points the router at v.
func (r *running) use(ctx context.Context, v api.Versions) {
	// During a promotion both roles can briefly point to the previous new copy.
	r.oldApp.move(v.Old.Port)
	r.newApp.move(v.New.Port)
	r.oldApp.check(ctx, r.hc)
	r.newApp.check(ctx, r.hc)
	r.current.Store(&v)
	log.Printf("new is %s on %d, old is %s on %d", v.New.Commit, v.New.Port, v.Old.Commit, v.Old.Port)
	r.moved()
}

// refresh asks the hub which copies to use.
func (r *running) refresh(ctx context.Context, hub *api.Client, service string) error {
	v, err := hub.Versions(ctx, service)
	if err != nil {
		return err
	}
	if v == (api.Versions{}) {
		v = before
	} else if err := v.Check(); err != nil {
		return err
	}
	if last := r.current.Load(); last == nil || *last != v {
		r.use(ctx, v)
	}

	// Retry a failed write without resetting the visit counts again.
	if r.saved == v {
		return nil
	}
	if err := saveJSON(r.file, v); err != nil {
		return err
	}
	r.saved = v
	return nil
}

// start picks the copies to use before the first visitor.
func (r *running) start(ctx context.Context, hub *api.Client, service string) {
	err := r.refresh(ctx, hub, service)
	if err == nil || r.current.Load() != nil {
		return
	}
	var v api.Versions
	data, readErr := os.ReadFile(r.file)
	if readErr != nil || json.Unmarshal(data, &v) != nil || v.Check() != nil {
		log.Println("no usable saved versions, using default ports:", err)
		r.use(ctx, before)
		return
	}
	log.Println("hub is down, using the saved versions:", err)
	r.use(ctx, v)
}

// watch keeps refreshing in the background.
func (r *running) watch(ctx context.Context, hub *api.Client, service string) {
	for range time.Tick(2 * time.Second) {
		if err := r.refresh(ctx, hub, service); err != nil {
			log.Println("refresh versions:", err)
		}
	}
}

// saveJSON writes a new file, then swaps it in, so a crash can't leave half a file.
func saveJSON(file string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(file+".tmp", data, 0o644); err != nil {
		return err
	}
	return os.Rename(file+".tmp", file)
}
