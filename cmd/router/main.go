package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"errors"
)

// pinned lists the addresses that go to the old version.
var pinned = []string{"/reports", "/api/reports"}

// usesOld reports whether a path belongs to a pinned feature.
func usesOld(path string) bool {
	for _, p := range pinned {
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	return false
}

// proxyTo returns a handler that forwards requests to one version.
func proxyTo(name, addr string) *httputil.ReverseProxy {
	target, err := url.Parse(addr)
	if err != nil {
		log.Fatal(err)
	}
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			r.SetXForwarded()
			r.Out.Host = r.In.Host
		},
		ModifyResponse: func(res *http.Response) error {
			res.Header.Set("X-Mini-Version", name)
			return nil
		},
	}
}

var errNotFound = errors.New("file not found")

// withFallback asks first. If first answers 404, it asks second instead.
func withFallback(first *httputil.ReverseProxy, second http.Handler) http.Handler {
	p := *first // copy it, so normal pages keep their own 404s
	label := first.ModifyResponse

	p.ModifyResponse = func(res *http.Response) error {
		if res.StatusCode == http.StatusNotFound {
			return errNotFound
		}
		return label(res)
	}
	p.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		if errors.Is(err, errNotFound) {
			second.ServeHTTP(w, r)
			return
		}
		log.Println("router:", err)
		w.WriteHeader(http.StatusBadGateway)
	}
	return &p
}

func main() {
	newApp := proxyTo("new", "http://127.0.0.1:3001")
	oldApp := proxyTo("old", "http://127.0.0.1:3002")

	files := withFallback(newApp, oldApp)

	router := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case usesOld(r.URL.Path):
			oldApp.ServeHTTP(w, r)
		case strings.HasPrefix(r.URL.Path, "/_next/static/"):
			files.ServeHTTP(w, r)
		default:
			newApp.ServeHTTP(w, r)
		}
	})

	log.Println("router on http://localhost:8090")
	log.Fatal(http.ListenAndServe("127.0.0.1:8090", router))
}
