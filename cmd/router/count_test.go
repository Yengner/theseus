package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServeCounts(t *testing.T) {
	broken := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	tr := newTracker()
	visit := func(ctx context.Context, path string) {
		r := httptest.NewRequest("GET", path, nil).WithContext(ctx)
		serve(broken, httptest.NewRecorder(), r, tr.add)
	}

	visit(context.Background(), "/reports")
	visit(context.Background(), "/api/reports/csv")
	visit(context.Background(), "/reports-new") // a different page

	left, leave := context.WithCancel(context.Background())
	leave()
	visit(left, "/reports") // closed the page early

	own, others := tr.totals("reports")
	if own != (counts{2, 2}) || others != (counts{1, 1}) {
		t.Errorf("got %v and %v, want {2 2} and {1 1}", own, others)
	}
}
