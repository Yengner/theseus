package hub

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPDeploy(t *testing.T) {
	handler := newHub(t).Handler()

	// Each step runs in order against the same hub.
	steps := []struct {
		name, method, path, body string
		wantCode                 int
		wantBody                 string
	}{
		{"ask for b", "PUT", "/v1/services/web/desired", `{"image":"b"}`, 204, ""},
		{"agent gets a plan", "POST", "/v1/services/web/heartbeat", `{"image":"a","healthy":true}`, 200,
			`{"plan":{"id":"1","from":"a","to":"b"}}`},
		{"agent reports success", "POST", "/v1/services/web/plans/1/result", `{"status":"succeeded"}`, 204, ""},
		{"agent repeats itself", "POST", "/v1/services/web/plans/1/result", `{"status":"succeeded"}`, 409, "plan is not open"},
		{"nothing left to do", "POST", "/v1/services/web/heartbeat", `{"image":"b","healthy":true}`, 200, `{"plan":null}`},
		{"empty image", "PUT", "/v1/services/web/desired", `{}`, 400, "image is required"},
		{"broken JSON", "POST", "/v1/services/web/heartbeat", `{`, 400, "invalid JSON"},
		{"unknown status", "POST", "/v1/services/web/plans/1/result", `{"status":"meh"}`, 400, "unknown status"},
	}

	for _, s := range steps {
		req := httptest.NewRequest(s.method, s.path, strings.NewReader(s.body))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != s.wantCode {
			t.Errorf("%s: code = %d %s, want %d", s.name, rec.Code, http.StatusText(rec.Code), s.wantCode)
		}
		if !strings.Contains(rec.Body.String(), s.wantBody) {
			t.Errorf("%s: body = %q, want %q", s.name, rec.Body.String(), s.wantBody)
		}
	}
}
