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
		{"starts empty", "GET", "", 200, `{"paths":[]}`},
		{"pin", "PUT", `{"path":"/reports","pinned":true,"reason":"wrong totals"}`, 204, ""},
		{"it's listed", "GET", "", 200, `{"paths":["/reports"]}`},
		{"no reason", "PUT", `{"path":"/reports","pinned":false}`, 400, "reason is required"},
		{"no first slash", "PUT", `{"path":"reports","pinned":true,"reason":"x"}`, 400, "path must look like"},
		{"extra last slash", "PUT", `{"path":"/reports/","pinned":true,"reason":"x"}`, 400, "path must look like"},
		{"unpin", "PUT", `{"path":"/reports","pinned":false,"reason":"fixed"}`, 204, ""},
		{"empty again", "GET", "", 200, `{"paths":[]}`},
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
