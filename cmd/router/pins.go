package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Yengner/theseus/internal/api"
)

// pinList is the router's own copy of what goes to the old version.
type pinList struct {
	mu       sync.Mutex // one refresh at a time
	file     string     // the last list we got, kept for restarts
	features atomic.Pointer[[]string]
}

// load reads the list saved before the last restart.
func (l *pinList) load() error {
	data, err := os.ReadFile(l.file)
	if err != nil {
		return err
	}
	var features []string
	if err := json.Unmarshal(data, &features); err != nil {
		return err
	}
	l.features.Store(&features)
	return nil
}

// refresh asks the hub for the list. If the hub can't answer, the old list stays.
func (l *pinList) refresh(ctx context.Context, hub *api.Client, service string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	features, err := hub.Pins(ctx, service)
	if err != nil {
		return err
	}
	if last := l.features.Load(); last != nil && slices.Equal(*last, features) {
		return nil
	}
	l.features.Store(&features)
	log.Printf("on the old version now: %v", features)
	return l.save(features)
}

// save writes a new file, then swaps it in, so a crash can't leave half a file.
func (l *pinList) save(features []string) error {
	data, err := json.Marshal(features)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(l.file), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(l.file+".tmp", data, 0o644); err != nil {
		return err
	}
	return os.Rename(l.file+".tmp", l.file)
}

// watch keeps refreshing in the background.
func (l *pinList) watch(ctx context.Context, hub *api.Client, service string) {
	for range time.Tick(2 * time.Second) {
		if err := l.refresh(ctx, hub, service); err != nil {
			log.Println("keeping the last pins:", err)
		}
	}
}

// has reports whether a feature is pinned.
func (l *pinList) has(feature string) bool {
	return slices.Contains(*l.features.Load(), feature)
}

// pin sends a feature to the old version.
func (l *pinList) pin(ctx context.Context, hub *api.Client, service, feature, reason string) error {
	change := api.PinChange{Feature: feature, Pinned: true, Reason: reason}
	if err := hub.ChangePin(ctx, service, change); err != nil {
		return err
	}
	return l.refresh(ctx, hub, service)
}
