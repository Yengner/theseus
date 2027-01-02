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
	trying  stage = iota // sending half the visits to old, to compare
	holding              // old works, so everything goes there
	resting              // old is no better, so leave it alone for a while
)

const (
	tryVisits = 10              // for each version
	tryTime   = time.Minute     // then it's too quiet to compare
	restTime  = 5 * time.Minute // before trying again
)

// rescue is one feature in trouble.
type rescue struct {
	stage stage
	why   string
	now   counts    // how new does during the try
	old   counts    // how old does at the same time
	gone  int       // how many of old's answers were 404
	turn  int       // visits so far, to split them in half
	until time.Time // when the try or the rest ends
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
	rs.active[feature] = &rescue{stage: trying, why: why, until: time.Now().Add(tryTime)}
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
		if method != http.MethodGet && method != http.MethodHead {
			return false // it could save something, so it's not a test
		}
		r.turn++
		return r.turn%2 == 0 // the other half stays on new
	default:
		return r.stage == holding
	}
}

// result counts one visit during a try. Both versions get visits at the same moment, so if
// the cause is something they share, like the database, both fail and nothing moves.
func (rs *rescuer) result(feature string, old bool, status int) {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	r := rs.active[feature]
	if r == nil || r.stage != trying {
		return
	}
	side := &r.now
	if old {
		side = &r.old
		if status == http.StatusNotFound {
			r.gone++
		}
	}
	side.visits++
	if status >= 500 {
		side.errors++
	}
	if r.now.visits < tryVisits || r.old.visits < tryVisits {
		return
	}

	switch {
	case r.now.errorRate() <= bigJump:
		log.Printf("%s works on new again, so nothing moves", feature)
		delete(rs.active, feature)
	case r.gone*2 >= r.old.visits: // a few are normal: people open wrong links
		rs.rest(feature, r, "The last version doesn't have this page, so there's nothing to go back to")
	case r.old.errorRate() > bigJump:
		rs.rest(feature, r, "It fails on old too, so switching won't help")
	default:
		log.Printf("%s works on old, switching", feature)
		r.stage = holding
		rs.save()
	}
}

// rest leaves a feature on new for a while. The caller holds mu.
func (rs *rescuer) rest(feature string, r *rescue, why string) {
	log.Printf("%s stays on new: %s", feature, why)
	r.stage, r.why, r.until = resting, why, time.Now().Add(restTime)
}

// stuck says why going back won't help a broken feature, or "" if that isn't so.
func (rs *rescuer) stuck(feature string) string {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if r := rs.active[feature]; r != nil && r.stage == resting {
		return r.why
	}
	return ""
}

// tick saves finished switches in the hub, and ends tries and rests that took long enough.
func (rs *rescuer) tick(now time.Time) {
	toPin := map[string]string{}
	rs.mu.Lock()
	for name, r := range rs.active {
		switch {
		case r.stage == holding:
			toPin[name] = r.why
		case now.After(r.until):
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
