package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/Yengner/theseus/internal/api"
	"github.com/Yengner/theseus/internal/health"
	"github.com/Yengner/theseus/internal/key"
	"github.com/Yengner/theseus/internal/routes"
	"log"
	"maps"
	"net/http"
	"net/http/httputil"

	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// proxyTo returns a handler that forwards requests to one version.
func proxyTo(v *version) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(v.addr.Load())
			r.SetXForwarded()
			r.Out.Host = r.In.Host
		},
		ModifyResponse: func(res *http.Response) error {
			res.Header.Set("X-Theseus-Version", v.name)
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
	addr := flag.String("addr", "127.0.0.1:8090", "address to listen on")
	state := flag.String("state", ".theseus", "folder for files that survive a restart")
	service := flag.String("service", "deepvisor", "service whose pins to follow")
	mapFile := flag.String("map", "theseus.map.json", "feature map written by \"theseus map\"")
	flag.StringVar(&healthPath, "health", healthPath, "page that answers 200 when the app works")
	flag.Parse()
	saved := filepath.Join(*state, *service) // each app keeps its own files

	secret, err := key.Load()
	if err != nil {
		log.Fatal(err)
	}

	features, err := loadMap(*mapFile)
	if err != nil {
		log.Fatal("can't read the feature map (make one with \"theseus map\"): ", err)
	}
	pages := &sites{folder: filepath.Join(saved, "maps")}
	pages.use(features)

	newApp, oldApp := newVersion("new"), newVersion("old")
	visits, oldVisits := newTracker(), newTracker()

	ctx := context.Background()
	hubURL := os.Getenv("THESEUS_HUB")
	if hubURL == "" {
		hubURL = "http://127.0.0.1:7070"
	}
	hub := api.NewClient(hubURL, secret)
	hc := health.New(nil)
	trial := newCanary(hc)
	files := withFallback(proxyTo(newApp), oldApp.handler)
	trialFiles := withFallback(proxyTo(trial.app), files)
	go trial.watch(ctx, hub, *service)

	copies := &running{
		newApp: newApp,
		oldApp: oldApp,
		hc:     hc,
		file:   filepath.Join(saved, "versions.json"),
	}
	copies.moved = func() {
		// Start fresh so the last pair's errors don't count against this pair.
		visits.forgetAll()
		oldVisits.forgetAll()
		pages.follow(copies.current.Load().New.Commit)
	}
	copies.start(ctx, hub, *service)
	go copies.watch(ctx, hub, *service)
	go newApp.watch(ctx, hc)
	go oldApp.watch(ctx, hc)

	pins := &pinList{file: filepath.Join(saved, "pins.json")}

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
	rescues.file = filepath.Join(saved, "holds.json")
	if err := rescues.load(); err != nil {
		log.Fatal("can't read the saved switches: ", err)
	}
	go rescues.watch()

	names := func() []string { return slices.Collect(maps.Keys(pages.now.Load().features)) }
	go visits.watch(names, func(feature, why string) bool {
		if pages.now.Load().features[feature].Shared {
			log.Printf("%s looks broken (%s). It's shared, so a person has to decide", feature, why)
			return false // keep counting, so the dashboard shows it until it's fixed
		}
		rescues.start(feature, why)
		return true
	})

	go oldVisits.watch(func() []string { return nil }, nil) // nothing to switch to, so it only forgets old visits

	flow := &traffic{}
	go sendReports(ctx, hub, *service, func() api.RouterReport {
		report := newReport(pages.now.Load().features, visits, oldVisits, pins, rescues, newApp, oldApp)
		report.Running, report.Canary = *copies.current.Load(), trial.report()
		report.Minute = flow.full(time.Now())
		return report
	})

	router := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		feature := pages.now.Load().table.Feature(path)
		rescued := oldApp.up.Load() && rescues.wantsOld(feature, r.Method)
		pinned := pins.has(feature)
		static := strings.HasPrefix(path, "/_next/static/")
		if !rescued && !pinned && trial.takes(w, r) { // a feature on old stays there
			if static {
				trialFiles.ServeHTTP(w, r)
			} else {
				serve(trial.app.handler, w, r, feature, flow.also("canary", trial.add))
			}
			return
		}
		v := choose(rescued || pinned, newApp, oldApp)
		switch {
		case v == nil:
			if !static { // files aren't visits
				flow.add("", feature, http.StatusServiceUnavailable, time.Now())
			}
			http.Error(w, "This page is down for a moment. Please try again soon.", http.StatusServiceUnavailable)
		case v == newApp && static:
			files.ServeHTTP(w, r)
		case rescued:
			serve(v.handler, w, r, feature, flow.also("old", func(feature string, status int) {
				rescues.result(feature, true, status)
			}))
		case v == newApp:
			serve(v.handler, w, r, feature, flow.also("new", func(feature string, status int) {
				visits.add(feature, status)
				rescues.result(feature, false, status)
			}))
		default:
			serve(v.handler, w, r, feature, flow.also("old", oldVisits.add))
		}
	})

	log.Printf("%s is on http://%s", *service, *addr)
	log.Fatal(http.ListenAndServe(*addr, router))
}
