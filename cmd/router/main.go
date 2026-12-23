package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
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
func proxyTo(name, addr string) http.Handler {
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

func main() {
	newApp := proxyTo("new", "http://127.0.0.1:3001")
	oldApp := proxyTo("old", "http://127.0.0.1:3002")

	router := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if usesOld(r.URL.Path) {
			oldApp.ServeHTTP(w, r)
			return
		}
		newApp.ServeHTTP(w, r)
	})

	log.Println("router on http://localhost:8090")
	log.Fatal(http.ListenAndServe("127.0.0.1:8090", router))
}
