package ship

import (
	"strings"
	"testing"

	"github.com/Yengner/theseus/internal/api"
)

func TestDecide(t *testing.T) {
	tests := []struct {
		name        string
		change      func(s *api.AppState) // starts from a healthy app
		wantProblem string                // empty means new may become old
		wantWarning bool
	}{
		{"healthy", func(s *api.AppState) {}, "", false},
		{"a few errors are normal", func(s *api.AppState) { s.Router.Features[0].Errors = 10 }, "", false},
		{"no visits", func(s *api.AppState) { s.Router.Features[0].Visits = 0 }, "", true},
		{"quiet router", func(s *api.AppState) { s.SecondsAgo = 11 }, "11 seconds ago", false},
		{"new is down", func(s *api.AppState) { s.Router.NewUp = false }, "new is down", false},
		{"pinned", func(s *api.AppState) { s.Pins = []api.OnOld{{Feature: "reports"}} }, "reports is on old", false},
		{"mid-switch", func(s *api.AppState) { s.Router.Features[0].Switching = true }, "being switched", false},
		{"needs a person", func(s *api.AppState) { s.Router.Features[0].Trouble = "it's shared" }, "needs you", false},
		{"1 of 2 failed", func(s *api.AppState) {
			s.Router.Features[0].Visits, s.Router.Features[0].Errors = 2, 1
		}, "1 of 2", false},
	}
	for _, tt := range tests {
		s := api.AppState{SecondsAgo: 1, Router: api.RouterReport{
			NewUp: true, Features: []api.FeatureReport{{Name: "reports", Visits: 100}},
		}}
		tt.change(&s)
		d := Decide(s)

		got := strings.Join(d.Problems, "; ")
		if (got == "") != (tt.wantProblem == "") || !strings.Contains(got, tt.wantProblem) {
			t.Errorf("%s: problems = %q, want %q", tt.name, got, tt.wantProblem)
		}
		if (d.Warning != "") != tt.wantWarning {
			t.Errorf("%s: warning = %q", tt.name, d.Warning)
		}
	}
}

func TestNext(t *testing.T) {
	a, b, c := api.Version{Commit: "a", Port: 3001}, api.Version{Commit: "b", Port: 3002}, api.Version{Commit: "c", Port: 3003}
	now := api.Versions{New: b, Old: a}

	after, retire := Next(now, c, true)
	if after != (api.Versions{New: c, Old: b}) || retire != a {
		t.Errorf("b was healthy: got %v, stop %v", after, retire)
	}
	after, retire = Next(now, c, false)
	if after != (api.Versions{New: c, Old: a}) || retire != b {
		t.Errorf("b had a problem: got %v, stop %v", after, retire)
	}
}
