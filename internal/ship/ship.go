// Package ship decides what happens to the running versions when a new one ships.
package ship

import (
	"fmt"

	"github.com/Yengner/theseus/internal/api"
)

const (
	maxAge    = 10   // seconds; an older report proves nothing
	errorRate = 0.11 // same limit the router uses
)

// Decision says whether today's new version may become old.
type Decision struct {
	Problems []string // any problem keeps today's old
	Warning  string   // allowed, but worth knowing
}

// Decide looks for a reason not to trust the new version.
func Decide(s api.AppState) Decision {
	var d Decision
	problem := func(format string, args ...any) {
		d.Problems = append(d.Problems, fmt.Sprintf(format, args...))
	}

	if s.SecondsAgo > maxAge {
		problem("the router last reported %d seconds ago", s.SecondsAgo)
	}
	if !s.Router.NewUp {
		problem("new is down")
	}
	for _, p := range s.Pins {
		problem("%s is on old", p.Feature)
	}

	visits := 0
	for _, f := range s.Router.Features {
		visits += f.Visits
		switch {
		case f.Switching:
			problem("%s is being switched right now", f.Name)
		case f.Trouble != "":
			problem("%s needs you: %s", f.Name, f.Trouble)
		case f.Visits > 0 && float64(f.Errors)/float64(f.Visits) >= errorRate:
			problem("%s failed %d of %d visits", f.Name, f.Errors, f.Visits)
		}
	}
	if visits == 0 {
		d.Warning = "nobody visited in the last minute, so there's no proof that new works"
	}
	return d
}

// Next works out who is new and old after shipping next, and which copy to stop.
func Next(now api.Versions, next api.Version, promote bool) (after api.Versions, retire api.Version) {
	if promote {
		return api.Versions{New: next, Old: now.New}, now.Old
	}
	return api.Versions{New: next, Old: now.Old}, now.New
}
