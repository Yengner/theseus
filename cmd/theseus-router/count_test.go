package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Yengner/theseus/internal/routes"
)

func TestServeCounts(t *testing.T) {
	broken := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	tr := newTracker()
	table := routes.NewTable(routes.Map{"reports": {Paths: []string{"/reports", "/api/reports/csv"}}})
	visit := func(ctx context.Context, path string) {
		r := httptest.NewRequest("GET", path, nil).WithContext(ctx)
		serve(broken, httptest.NewRecorder(), r, table.Feature(path), tr.add)
	}

	visit(context.Background(), "/reports")
	visit(context.Background(), "/api/reports/csv")
	visit(context.Background(), "/reports-new") // a different page

	left, leave := context.WithCancel(context.Background())
	leave()
	visit(left, "/reports") // closed the page early

	if got, other := tr.total("reports"), tr.total("other"); got != (counts{2, 2}) || other != (counts{1, 1}) {
		t.Errorf("got %v and %v, want {2 2} and {1 1}", got, other)
	}
}
