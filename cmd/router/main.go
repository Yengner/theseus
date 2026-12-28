package main

import (
	"context"
	"errors"
	"github.com/Yengner/mini-apollo/internal/api"
	"github.com/Yengner/mini-apollo/internal/health"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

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
	newProxy := proxyTo("new", "http://127.0.0.1:3001")
	oldProxy := proxyTo("old", "http://127.0.0.1:3002")
	files := withFallback(newProxy, oldProxy)

	newApp := &version{name: "new", handler: newProxy}
	oldApp := &version{name: "old", handler: oldProxy}

	ctx := context.Background()
	hc := health.New(map[string]string{
		"new": "http://127.0.0.1:3001/login",
		"old": "http://127.0.0.1:3002/login",
	})

	for _, v := range []*version{newApp, oldApp} {
		v.check(ctx, hc)
		go v.watch(ctx, hc)
	}

	// pinned lists the addresses that go to the old version.
	pins := &pinList{file: ".mini/pins.json"}
	hub := api.NewClient("http://127.0.0.1:7070")
	if err := pins.refresh(ctx, hub, "deepvisor"); err != nil {
		log.Println("hub:", err)
		if pins.paths.Load() == nil {
			if err := pins.load(); err != nil {
				log.Fatal("no hub and no saved pins, so it isn't safe to start: ", err)
			}
			log.Println("using the saved pins")
		}
	}
	go pins.watch(ctx, hub, "deepvisor")

	router := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		v := choose(pins.usesOld(r.URL.Path), newApp, oldApp)
		switch {
		case v == nil:
			http.Error(w, "This page is down for a moment. Please try again soon.", http.StatusServiceUnavailable)
		case v == newApp && strings.HasPrefix(r.URL.Path, "/_next/static/"):
			files.ServeHTTP(w, r)
		default:
			v.handler.ServeHTTP(w, r)
		}
	})

	log.Println("router on http://localhost:8090")
	log.Fatal(http.ListenAndServe("127.0.0.1:8090", router))
}
