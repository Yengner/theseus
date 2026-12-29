package main

import (
	"net/http"
	"time"
)

// recorder remembers the status code that was sent.
type recorder struct {
	http.ResponseWriter
	status int
}

func (r *recorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// Unwrap lets the proxy reach the real writer, so streaming still works.
func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// serve lets next answer, then tells done how it went.
func serve(next http.Handler, w http.ResponseWriter, r *http.Request, feature string, done func(feature string, status int)) {
	rec := &recorder{ResponseWriter: w, status: http.StatusOK}
	next.ServeHTTP(rec, r)
	if r.Context().Err() != nil {
		return // the visitor closed the page, so nothing failed
	}
	done(feature, rec.status)
}

// watch looks at the last minute every 10 seconds and reports broken features.
func (t *tracker) watch(names []string, normal float64, broken func(feature, why string)) {
	for range time.Tick(2 * time.Second) {
		for _, name := range names {
			own, others := t.totals(name)
			if bad, why := judge(own, others, normal); bad {
				broken(name, why)
				t.forget(name) // these errors are dealt with, so don't report them again
			}
		}
		t.rotate()
	}
}
