package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Yengner/theseus/internal/health"
)

func TestChoose(t *testing.T) {
	tests := []struct {
		name         string
		path         bool
		newUp, oldUp bool
		want         string
	}{
		{"normal page", false, true, true, "new"},
		{"pinned page", true, true, true, "old"},
		{"new crashed", false, false, true, "old"},
		{"old crashed, normal page", false, true, false, "new"},
		{"old crashed, pinned page", true, true, false, "nobody"},
		{"both crashed", false, false, false, "nobody"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newApp, oldApp := &version{name: "new"}, &version{name: "old"}
			newApp.up.Store(tt.newUp)
			oldApp.up.Store(tt.oldUp)

			got := "nobody"
			if v := choose(tt.path, newApp, oldApp); v != nil {
				got = v.name
			}
			if got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}

// One slow answer used to move every visitor.
func TestSlowIsntDown(t *testing.T) {
	var slow atomic.Bool
	app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if slow.Load() {
			select {
			case <-r.Context().Done():
			case <-time.After(time.Second):
			}
		}
	}))
	defer app.Close()
	u, err := url.Parse(app.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}
	hc := &health.HTTP{Client: &http.Client{Timeout: 50 * time.Millisecond}}
	v := newVersion("new")
	check := func(want bool, when string) {
		t.Helper()
		v.check(t.Context(), hc)
		if v.up.Load() != want {
			t.Errorf("%s: up = %v, want %v", when, v.up.Load(), want)
		}
	}

	slow.Store(true)
	v.move(port)
	check(false, "a new copy that's slow the first time")
	slow.Store(false)
	check(true, "it answered")
	slow.Store(true)
	check(true, "slow once")
	check(true, "slow twice")
	slow.Store(false)
	check(true, "it answered, so the count starts over")
	slow.Store(true)
	check(true, "slow once more")
	check(true, "slow twice more")
	check(false, "slow three times in a row")
	check(false, "still slow")
	slow.Store(false)
	check(true, "back to normal")
	app.Close()
	check(false, "stopped, so it refuses right away")
}
