package hub

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Yengner/theseus/internal/api"
)

func TestOverview(t *testing.T) {
	h := newHub(t)
	if err := h.SaveRouterReport("deepvisor", api.RouterReport{NewUp: true}); err != nil {
		t.Fatal(err)
	}
	// The router went quiet a minute ago.
	if _, err := h.db.Exec(`UPDATE routers SET updated_at = datetime('now', '-60 seconds')`); err != nil {
		t.Fatal(err)
	}
	for _, err := range []error{
		h.Pin("deepvisor", "leads", "first"),
		h.Unpin("deepvisor", "leads", "fixed"),
		h.Pin("deepvisor", "leads", "broke again"),
		h.Pin("shop", "cart", "another app"),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}

	o, err := h.Overview("deepvisor")
	if err != nil {
		t.Fatal(err)
	}
	if o.SecondsAgo < 60 || o.SecondsAgo > 65 {
		t.Errorf("seconds ago = %d, want about 60", o.SecondsAgo)
	}
	if len(o.Pins) != 1 || o.Pins[0].Reason != "broke again" {
		t.Errorf("pins = %+v, want leads with its newest reason", o.Pins)
	}
	if len(o.History) != 3 || o.History[0].Reason != "broke again" {
		t.Errorf("history = %+v, want 3 with the newest first", o.History)
	}
}

func TestDashboardPages(t *testing.T) {
	h := newHub(t)
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.Handler().ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		return rec
	}
	if rec := get("/"); rec.Code != 404 {
		t.Errorf("before a router connects: got %d, want 404", rec.Code)
	}
	if err := h.SaveRouterReport("deepvisor", api.RouterReport{}); err != nil {
		t.Fatal(err)
	}
	if rec := get("/"); rec.Header().Get("Location") != "/apps/deepvisor" {
		t.Errorf("home went to %q", rec.Header().Get("Location"))
	}
	if rec := get("/apps/deepvisor"); !strings.Contains(rec.Body.String(), "<title>Theseus") {
		t.Error("the page didn't load")
	}
}
