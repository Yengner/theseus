package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/Yengner/theseus/internal/api"
	"github.com/Yengner/theseus/internal/health"
	"github.com/Yengner/theseus/internal/routes"
	"github.com/Yengner/theseus/internal/key"
	"log"
	"maps"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"slices"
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
			res.Header.Set("X-Theseus-Version", name)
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

// loadMap reads the file "theseus map" wrote.
func loadMap(file string) (routes.Map, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var m routes.Map
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return m, nil
}

func main() {
	service := flag.String("service", "deepvisor", "service whose pins to follow")
	mapFile := flag.String("map", "theseus.map.json", "feature map written by \"theseus map\"")
	flag.Parse()

	secret, err := key.Load()
	if err != nil {
		log.Fatal(err)
	}

	features, err := loadMap(*mapFile)
	if err != nil {
		log.Fatal("can't read the feature map (make one with \"theseus map\"): ", err)
	}
	table := routes.NewTable(features)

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

	// pins lists the features that go to the old version.
	pins := &pinList{file: ".theseus/pins.json"}
	hub := api.NewClient("http://127.0.0.1:7070", secret)
	if err := pins.refresh(ctx, hub, *service); err != nil {
		log.Println("hub:", err)
		if pins.features.Load() == nil {
			if err := pins.load(); err != nil {
				log.Fatal("no hub and no saved pins, so it isn't safe to start: ", err)
			}
			log.Println("using the saved pins")
		}
	}
	go pins.watch(ctx, hub, *service)

	rescues := newRescuer(func(feature, reason string) error {
		return pins.pin(ctx, hub, *service, feature, reason)
	})
	go rescues.watch()

	visits := newTracker()
	go visits.watch(slices.Collect(maps.Keys(features)), func(feature, why string) bool {
		if features[feature].Shared {
			log.Printf("%s looks broken (%s). It's shared, so a person has to decide", feature, why)
			return false // keep counting, so the dashboard shows it until it's fixed
		}
		rescues.start(feature, why)
		return true
	})

	oldVisits := newTracker()
	go oldVisits.watch(nil, nil) // nothing to switch to, so it only forgets old visits

	go sendReports(ctx, hub, *service, func() api.RouterReport {
		return newReport(features, visits, oldVisits, pins, rescues, newApp, oldApp)
	})

	router := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		feature := table.Feature(path)
		rescued := oldApp.up.Load() && rescues.wantsOld(feature, r.Method)
		v := choose(rescued || pins.has(feature), newApp, oldApp)
		switch {
		case v == nil:
			http.Error(w, "This page is down for a moment. Please try again soon.", http.StatusServiceUnavailable)
		case v == newApp && strings.HasPrefix(path, "/_next/static/"):
			files.ServeHTTP(w, r)
		case rescued:
			serve(v.handler, w, r, feature, rescues.result)
		case v == newApp:
			serve(v.handler, w, r, feature, visits.add)
		default:
			serve(v.handler, w, r, feature, oldVisits.add)
		}
	})

	log.Println("router on http://localhost:8090")
	log.Fatal(http.ListenAndServe("127.0.0.1:8090", router))
}
