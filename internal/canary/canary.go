// Package canary decides whether a new copy may get more visitors.
package canary

import (
	"fmt"

	"github.com/Yengner/theseus/internal/api"
)

const (
	minVisits = 20   // fewer than this proves nothing
	minErrors = 3    // one or two can be bad luck
	bigJump   = 0.10 // this far above today is trouble
)

// Verdict is what to do next.
type Verdict int

const (
	Wait    Verdict = iota // not enough visits yet
	Healthy                // give it more visitors
	Unsure                 // it fails, but so does today's version
	Broken                 // stop now
)

// Judge compares the canary with how each feature does for everyone else today.
func Judge(c api.CanaryReport, today []api.FeatureReport) (Verdict, string) {
	if !c.Up {
		return Broken, "it stopped answering"
	}
	rates := map[string]float64{}
	for _, f := range today {
		rates[f.Name] = rate(f)
	}

	visits, unsure := 0, ""
	for _, f := range c.Features {
		visits += f.Visits
		if f.Errors < minErrors || rate(f) < bigJump {
			continue
		}
		why := fmt.Sprintf("%s failed %d of %d visits", f.Name, f.Errors, f.Visits)
		if rate(f) >= rates[f.Name]+bigJump {
			return Broken, why
		}
		unsure = why + ", but it fails for everyone else too"
	}
	switch {
	case unsure != "":
		return Unsure, unsure
	case visits < minVisits:
		return Wait, fmt.Sprintf("only %d visits so far", visits)
	}
	return Healthy, ""
}

func rate(f api.FeatureReport) float64 {
	if f.Visits == 0 {
		return 0
	}
	return float64(f.Errors) / float64(f.Visits)
}
