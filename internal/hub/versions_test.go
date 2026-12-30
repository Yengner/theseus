package hub

import (
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/Yengner/theseus/internal/api"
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

func TestPortsCoverEveryApp(t *testing.T) {
	h := newHub(t)
	for service, v := range map[string]api.Versions{
		"deepvisor": {New: api.Version{Commit: "b", Port: 3004}, Old: api.Version{Commit: "a", Port: 3003}},
		"gametime":  {New: api.Version{Commit: "d", Port: 3001}, Old: api.Version{Commit: "c", Port: 3002}},
	} {
		if err := h.SetVersions(service, v); err != nil {
			t.Fatal(err)
		}
	}
	got, err := h.Ports()
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	if want := []int{3001, 3002, 3003, 3004}; !slices.Equal(got, want) {
		t.Errorf("ports = %v, want %v", got, want)
	}
}
