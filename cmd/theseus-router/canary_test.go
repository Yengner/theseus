package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Yengner/theseus/internal/api"
	"github.com/Yengner/theseus/internal/health"
)

func TestCanaryKeepsVisitorsWhereTheyAre(t *testing.T) {
	ctx := context.Background()
	c := newCanary(health.New(nil))
	at := api.Canary{Version: api.Version{Commit: "8a1b", Port: fakeApp(t, map[string]string{"/login": ""})}}
	gets := func(id string) bool {
		r := httptest.NewRequest("GET", "/", nil)
		r.AddCookie(&http.Cookie{Name: visitorCookie, Value: id})
		return c.takes(httptest.NewRecorder(), r)
	}
	if gets("1") {
		t.Fatal("there's no canary yet")
	}

	const people = 5000
	last := map[string]bool{}
	for _, share := range []int{5, 25, 50} {
		at.Share = share
		c.use(ctx, at)
		n := 0
		for i := range people {
			id := fmt.Sprint(i)
			got := gets(id)
			if last[id] && !got {
				t.Fatalf("visitor %s was moved off the canary at %d%%", id, share)
			}
			if got {
				last[id] = true
				n++
			}
		}
		if percent := n * 100 / people; percent < share-3 || percent > share+3 {
			t.Errorf("%d%% got the canary, want about %d%%", percent, share)
		}
	}

	c.use(ctx, api.Canary{})
	if gets("1") || c.report() != nil {
		t.Error("the canary is over, but still gets visitors")
	}
}

func TestCanaryGivesNewVisitorsANumber(t *testing.T) {
	c := newCanary(health.New(nil))
	c.use(context.Background(), api.Canary{Version: api.Version{Commit: "8a1b", Port: fakeApp(t, map[string]string{"/login": ""})}, Share: 50})
	w := httptest.NewRecorder()
	c.takes(w, httptest.NewRequest("GET", "/", nil))
	if cookies := w.Result().Cookies(); len(cookies) != 1 || cookies[0].Name != visitorCookie || !cookies[0].HttpOnly {
		t.Errorf("cookies = %v", cookies)
	}
}

func TestCanaryCountsStartOverAtEachShare(t *testing.T) {
	c := newCanary(health.New(nil))
	at := api.Canary{Version: api.Version{Commit: "8a1b", Port: 1}, Share: 5}
	c.use(context.Background(), at)
	c.add("scoring", 200)
	c.add("scoring", 500)
	if f := c.report().Features; len(f) != 1 || f[0].Visits != 2 || f[0].Errors != 1 {
		t.Errorf("features = %+v", f)
	}
	at.Share = 25
	c.use(context.Background(), at)
	if f := c.report().Features; len(f) != 0 {
		t.Errorf("old counts are still there: %+v", f)
	}
}
