package hub

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPPins(t *testing.T) {
	handler := newHub(t).Handler()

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
