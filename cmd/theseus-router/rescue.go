package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

type stage int

const (
	trying  stage = iota // sending a few visits to old, to see if it works
	holding              // old works, so everything goes there
	resting              // old failed too, so leave it alone for a while
)

const (
	tryVisits = 10
	restTime  = 5 * time.Minute
)

// rescue is one feature in trouble.
type rescue struct {
	stage stage
	why   string
	old   counts    // how old did during the try
	until time.Time // when resting ends
}

// rescuer moves broken features back to the old version.
type rescuer struct {
	pin  func(feature, reason string) error // saves the switch in the hub
	file string                             // switches the hub has yet to confirm

	mu     sync.Mutex
	active map[string]*rescue
}

func newRescuer(pin func(feature, reason string) error) *rescuer {
	return &rescuer{pin: pin, active: make(map[string]*rescue)}
}

// start begins a try, unless the feature already has one.
func (rs *rescuer) start(feature, why string) {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.active[feature] != nil {
		return
	}
	log.Printf("%s looks broken (%s), trying old", feature, why)
	rs.active[feature] = &rescue{stage: trying, why: why}
}

// wantsOld reports whether this visit should go to old.
func (rs *rescuer) wantsOld(feature, method string) bool {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	r := rs.active[feature]
	switch {
	case r == nil:
		return false
	case r.stage == trying:
		return method == http.MethodGet || method == http.MethodHead // only looking, not saving
	default:
		return r.stage == holding
	}
}

// result counts one visit that old answered, and decides after enough of them.
func (rs *rescuer) result(feature string, status int) {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	r := rs.active[feature]
	if r == nil || r.stage != trying {
		return
	}
	r.old.visits++
	if status >= 500 {
		r.old.errors++
	}
	if r.old.visits < tryVisits {
		return
	}
	if r.old.errorRate() > bigJump {
		log.Printf("%s fails on old too, so switching won't help", feature)
		r.stage, r.until = resting, time.Now().Add(restTime)
		return
	}
	log.Printf("%s works on old, switching", feature)
	r.stage = holding
	rs.save()
}

// stuck reports whether old failed too, so there's nothing left to try.
func (rs *rescuer) stuck(feature string) bool {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	r := rs.active[feature]
	return r != nil && r.stage == resting
}

// tick saves finished switches in the hub, and ends rests that are over.
func (rs *rescuer) tick(now time.Time) {
	toPin := map[string]string{}
	rs.mu.Lock()
	for name, r := range rs.active {
		switch {
		case r.stage == holding:
			toPin[name] = r.why
		case r.stage == resting && now.After(r.until):
			delete(rs.active, name)
		}
	}
	rs.mu.Unlock() // don't make visitors wait while we talk to the hub

	for name, why := range toPin {
		if err := rs.pin(name, "auto: "+why); err != nil {
			log.Printf("%s stays on old, but the hub didn't save it: %v", name, err)
			continue // try again on the next tick
		}
		rs.mu.Lock()
		delete(rs.active, name) // the hub's pin takes over
		rs.save()
		rs.mu.Unlock()
	}
}

func (rs *rescuer) watch() {
	for now := range time.Tick(2 * time.Second) {
		rs.tick(now)
	}
}

// switching reports whether a feature is on its way to old.
func (rs *rescuer) switching(feature string) bool {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	r := rs.active[feature]
	return r != nil && r.stage != resting
}

// save records switches still waiting for the hub. The caller holds mu.
func (rs *rescuer) save() {
	if rs.file == "" {
		return
	}

	holds := make(map[string]string)
	for name, r := range rs.active {
		if r.stage == holding {
			holds[name] = r.why
		}
	}

	if err := saveJSON(rs.file, holds); err != nil {
		log.Println("couldn't save switches, a restart may restore the wrong list:", holds, err)
	}
}

// load restores switches before the router starts taking requests.
func (rs *rescuer) load() error {
	data, err := os.ReadFile(rs.file)
	if errors.Is(err, os.ErrNotExist) {
		return nil // No switches have been saved yet.
	}
	if err != nil {
		return err
	}

	var holds map[string]string
	if err := json.Unmarshal(data, &holds); err != nil {
		return err
	}
	if holds == nil {
		return errors.New("expected a map of features and reasons in holds.json")
	}

	rs.mu.Lock()
	defer rs.mu.Unlock()
	for name, why := range holds {
		log.Printf("%s is still on old (%s), waiting for the hub", name, why)
		rs.active[name] = &rescue{stage: holding, why: why}
	}
	return nil
}
