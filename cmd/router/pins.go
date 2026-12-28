package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Yengner/theseus/internal/api"
)

// pinList is the router's own copy of what goes to the old version.
type pinList struct {
	mu    sync.Mutex // one refresh at a time
	file  string     // the last list we got, kept for restarts
	paths atomic.Pointer[[]string]
}

// load reads the list saved before the last restart.
func (l *pinList) load() error {
	data, err := os.ReadFile(l.file)
	if err != nil {
		return err
	}
	var paths []string
	if err := json.Unmarshal(data, &paths); err != nil {
		return err
	}
	l.paths.Store(&paths)
	return nil
}

// refresh asks the hub for the list. If the hub can't answer, the old list stays.
func (l *pinList) refresh(ctx context.Context, hub *api.Client, service string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	paths, err := hub.Pins(ctx, service)
	if err != nil {
		return err
	}
	if last := l.paths.Load(); last != nil && slices.Equal(*last, paths) {
		return nil
	}
	l.paths.Store(&paths)
	log.Printf("on the old version now: %v", paths)
	return l.save(paths)
}

// save writes a new file, then swaps it in, so a crash can't leave half a file.
func (l *pinList) save(paths []string) error {
	data, err := json.Marshal(paths)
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

// usesOld reports whether a path belongs to something pinned.
func (l *pinList) usesOld(path string) bool {
	for _, p := range *l.paths.Load() {
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	return false
}

// pinFeature pins every address of a feature, so no half gets left behind.
func (l *pinList) pinFeature(ctx context.Context, hub *api.Client, service, feature, reason string) error {
	for _, path := range features[feature] {
		change := api.PinChange{Path: path, Pinned: true, Reason: reason}
		if err := hub.ChangePin(ctx, service, change); err != nil {
			return err
		}
	}
	return l.refresh(ctx, hub, service)
}
