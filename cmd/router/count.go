package main

import (
	"net/http"
	"strings"
	"time"
)

// features lists the addresses that belong to each feature.
var features = map[string][]string{
	"reports":   {"/reports", "/api/reports"},
	"campaigns": {"/campaigns", "/api/campaigns"},
	"dashboard": {"/dashboard"},
}

// featureOf returns the feature a path belongs to, or "other".
func featureOf(path string) string {
	for name, addrs := range features {
		for _, a := range addrs {
			if path == a || strings.HasPrefix(path, a+"/") {
				return name
			}
		}
	}
	return "other"
}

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
func serve(next http.Handler, w http.ResponseWriter, r *http.Request, done func(feature string, status int)) {
	rec := &recorder{ResponseWriter: w, status: http.StatusOK}
	next.ServeHTTP(rec, r)
	if r.Context().Err() != nil {
		return // the visitor closed the page, so nothing failed
	}
	done(featureOf(r.URL.Path), rec.status)
}

// watch looks at the last minute every 10 seconds and reports broken features.
func (t *tracker) watch(normal float64, broken func(feature, why string)) {
	for range time.Tick(2 * time.Second) {
		for name := range features {
			own, others := t.totals(name)
			if bad, why := judge(own, others, normal); bad {
				broken(name, why)
				t.forget(name) // these errors are dealt with, so don't report them again
			}
		}
		t.rotate()
	}
}
