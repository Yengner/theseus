package main

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

// fakeApp starts an app that only has the files listed, and returns its port.
func fakeApp(t *testing.T, files map[string]string) int {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv.Listener.Addr().(*net.TCPAddr).Port
}

func TestWithFallback(t *testing.T) {
	newApp, oldApp := newVersion("new"), newVersion("old")
	newApp.move(fakeApp(t, map[string]string{"/both.js": "new copy", "/new.js": "new"}))
	oldApp.move(fakeApp(t, map[string]string{"/both.js": "old copy", "/old.js": "old"}))
	files := withFallback(proxyTo(newApp), oldApp.handler)

	tests := []struct {
		path    string
		status  int
		version string
	}{
		{"/new.js", 200, "new"},
		{"/both.js", 200, "new"},
		{"/old.js", 200, "old"},
		{"/missing.js", 404, "old"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			files.ServeHTTP(w, httptest.NewRequest("GET", tt.path, nil))
			if w.Code != tt.status || w.Header().Get("X-Theseus-Version") != tt.version {
				t.Errorf("got %d from %q, want %d from %q", w.Code, w.Header().Get("X-Theseus-Version"), tt.status, tt.version)
			}
		})
	}
}
