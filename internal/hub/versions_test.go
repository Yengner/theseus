package hub

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPVersions(t *testing.T) {
	handler := newHub(t).Handler()
	const good = `{"new":{"commit":"b","port":3003},"old":{"commit":"a","port":3001}}`

	// Each step runs in order against the same hub.
	steps := []struct {
		name, method, body string
		wantCode           int
		wantBody           string
	}{
		{"nothing yet", "GET", "", 200, `"port":0`},
		{"set", "PUT", good, 204, ""},
		{"no commit", "PUT", `{"new":{"port":3003},"old":{"commit":"a","port":3001}}`, 400, "new needs a commit"},
		{"bad port", "PUT", `{"new":{"commit":"b","port":3003},"old":{"commit":"a","port":80}}`, 400, "bad port"},
		{"same port", "PUT", `{"new":{"commit":"b","port":3001},"old":{"commit":"a","port":3001}}`, 400, "can't share"},
		{"mistakes changed nothing", "GET", "", 200, good},
	}
	for _, s := range steps {
		req := httptest.NewRequest(s.method, "/v1/services/deepvisor/versions", strings.NewReader(s.body))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != s.wantCode || !strings.Contains(rec.Body.String(), s.wantBody) {
			t.Errorf("%s: got %d %q, want %d %q", s.name, rec.Code, rec.Body.String(), s.wantCode, s.wantBody)
		}
	}
}
