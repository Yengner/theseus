package canary

import (
	"testing"

	"github.com/Yengner/theseus/internal/api"
)

func TestJudge(t *testing.T) {
	seen := func(name string, visits, errors int) []api.FeatureReport {
		return []api.FeatureReport{{Name: name, Visits: visits, Errors: errors}, {Name: "home", Visits: 10}}
	}
	for name, tt := range map[string]struct {
		down          bool
		canary, today []api.FeatureReport
		want          Verdict
	}{
		"good":                      {canary: seen("scoring", 15, 0), today: seen("scoring", 200, 0), want: Healthy},
		"too few visits":            {canary: seen("scoring", 5, 0), today: seen("scoring", 200, 0), want: Wait},
		"broken":                    {canary: seen("scoring", 5, 5), today: seen("scoring", 200, 0), want: Broken},
		"one unlucky error":         {canary: seen("scoring", 15, 1), today: seen("scoring", 200, 0), want: Healthy},
		"broken everywhere":         {canary: seen("scoring", 15, 15), today: seen("scoring", 200, 190), want: Unsure},
		"much worse than a bad day": {canary: seen("scoring", 15, 15), today: seen("scoring", 200, 40), want: Broken},
		"broken, nobody to compare": {canary: seen("scoring", 15, 15), want: Broken},
		"down":                      {down: true, canary: seen("scoring", 15, 0), today: seen("scoring", 200, 0), want: Broken},
	} {
		got, why := Judge(api.CanaryReport{Up: !tt.down, Features: tt.canary}, tt.today)
		if got != tt.want {
			t.Errorf("%s: got %d (%s), want %d", name, got, why, tt.want)
		}
	}
}
