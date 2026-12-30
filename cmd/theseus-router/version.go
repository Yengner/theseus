package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"sync/atomic"
	"time"

	"github.com/Yengner/theseus/internal/health"
)

// healthPath is a page that answers 200 when the app works.
var healthPath = "/login"

// version is one running copy of the app.
type version struct {
	name    string
	handler http.Handler
	addr    atomic.Pointer[url.URL] // where it runs, which can change
	up      atomic.Bool
}

func newVersion(name string) *version {
	v := &version{name: name}
	v.handler = proxyTo(v)
	return v
}

// move points the version at another port. Visits already on their way finish where they are.
func (v *version) move(port int) {
	v.addr.Store(&url.URL{Scheme: "http", Host: fmt.Sprintf("127.0.0.1:%d", port)})
}

// check asks once whether the version is up, and logs any change.
func (v *version) check(ctx context.Context, hc *health.HTTP) {
	addr := v.addr.Load()
	up := hc.Up(ctx, addr.String()+healthPath)
	if addr != v.addr.Load() {
		return // The check finished after a move.
	}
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

// choose picks who answers. It returns nil when nobody safe can.
func choose(pinned bool, newApp, oldApp *version) *version {
	switch {
	case pinned && oldApp.up.Load():
		return oldApp
	case pinned:
		return nil // the new copy is the one we pinned away from
	case newApp.up.Load():
		return newApp
	case oldApp.up.Load():
		return oldApp
	default:
		return nil
	}
}
