package hub

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Yengner/theseus/internal/api"
)

func TestChangesAreReplaced(t *testing.T) {
	h := newHub(t)
	get := func() *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/v1/services/gametime/changes", nil))
		return rec
	}
	if rec := get(); rec.Code != 404 {
		t.Errorf("before anyone asked GitHub: got %d, want 404", rec.Code)
	}
	for _, title := range []string{"first", "second"} {
		if err := h.SaveChanges("gametime", api.Changes{Changes: []api.Change{{Number: 1, Title: title}}}); err != nil {
			t.Fatal(err)
		}
	}
	body := get().Body.String()
	if !strings.Contains(body, "second") || strings.Contains(body, "first") || !strings.Contains(body, `"seconds_ago":0`) {
		t.Errorf("got %s", body)
	}

	rec := httptest.NewRecorder()
	RequireKey("secret", h.Handler()).ServeHTTP(rec, httptest.NewRequest("PUT", "/v1/services/gametime/changes", strings.NewReader("{}")))
	if rec.Code != 401 {
		t.Errorf("without the key: got %d, want 401", rec.Code)
	}
}
