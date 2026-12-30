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

// normal is how many visits usually fail: 1 in 100.
const normal = 0.01

// watch looks at the last minute every 10 seconds and passes on broken features.
// broken returns true once it has dealt with one, so its errors can be forgotten.
func (t *tracker) watch(names []string, broken func(feature, why string) bool) {
	for range time.Tick(10 * time.Second) {
		for _, name := range names {
			own, others := t.totals(name)
			if bad, why := judge(own, others, normal); bad {
				if broken(name, why) {
					t.forget(name)
				}
			}
		}
		t.rotate()
	}
}
