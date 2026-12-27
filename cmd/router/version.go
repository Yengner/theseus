package main

import (
	"context"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/Yengner/mini-apollo/internal/health"
)

// version is one running copy of the app.
type version struct {
	name    string
	handler http.Handler
	up      atomic.Bool
}

// check asks once whether the version is up, and logs any change.
func (v *version) check(ctx context.Context, hc *health.HTTP) {
	up := hc.Healthy(ctx, v.name)
	if v.up.Swap(up) != up {
		log.Printf("%s version is up: %v", v.name, up)
	}
}

// watch keeps checking in the background.
func (v *version) watch(ctx context.Context, hc *health.HTTP) {
	for range time.Tick(2 * time.Second) {
		v.check(ctx, hc)
	}
}

// choose picks who answers a path. It returns nil when nobody safe can.
func choose(path string, newApp, oldApp *version) *version {
	switch {
	case usesOld(path) && oldApp.up.Load():
		return oldApp
	case usesOld(path):
		return nil // the new copy is the one we pinned away from
	case newApp.up.Load():
		return newApp
	case oldApp.up.Load():
		return oldApp
	default:
		return nil
	}
}
