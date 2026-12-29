package hub

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Yengner/theseus/internal/api"
)

func TestHTTPPins(t *testing.T) {
	h := newHub(t)
	report := api.RouterReport{Features: []api.FeatureReport{{Name: "reports"}}}
	if err := h.SaveRouterReport("deepvisor", report); err != nil {
		t.Fatal(err)
	}
	handler := h.Handler()

	// Each step runs in order against the same hub.
	steps := []struct {
		name, method, body string
		wantCode           int
		wantBody           string
	}{
		{"starts empty", "GET", "", 200, `{"features":[]}`},
		{"pin", "PUT", `{"feature":"reports","pinned":true,"reason":"wrong totals"}`, 204, ""},
		{"it's listed", "GET", "", 200, `{"features":["reports"]}`},
		{"no reason", "PUT", `{"feature":"reports","pinned":false}`, 400, "reason is required"},
		{"no name", "PUT", `{"pinned":true,"reason":"x"}`, 400, "feature must be a name like reports"},
		{"a path, not a name", "PUT", `{"feature":"/reports","pinned":true,"reason":"x"}`, 400, "feature must be a name like reports"},
		{"a typo", "PUT", `{"feature":"report","pinned":true,"reason":"x"}`, 404, "no feature called report"},
		{"unpin", "PUT", `{"feature":"reports","pinned":false,"reason":"fixed"}`, 204, ""},
		{"empty again", "GET", "", 200, `{"features":[]}`},
	}
	for _, s := range steps {
		req := httptest.NewRequest(s.method, "/v1/services/deepvisor/pins", strings.NewReader(s.body))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != s.wantCode || !strings.Contains(rec.Body.String(), s.wantBody) {
			t.Errorf("%s: got %d %q, want %d %q", s.name, rec.Code, rec.Body.String(), s.wantCode, s.wantBody)
		}
	}
}

func TestPinNeedsARouter(t *testing.T) {
	body := strings.NewReader(`{"feature":"reports","pinned":true,"reason":"x"}`)
	req := httptest.NewRequest("PUT", "/v1/services/deepvisor/pins", body)
	rec := httptest.NewRecorder()
	newHub(t).Handler().ServeHTTP(rec, req)
	if rec.Code != 409 {
		t.Errorf("got %d %q, want 409", rec.Code, rec.Body.String())
	}
}
