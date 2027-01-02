package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Yengner/theseus/internal/api"
	"github.com/Yengner/theseus/internal/health"
	"github.com/Yengner/theseus/internal/routes"
)

// A page added by a release is watched right away, without a restart.
func TestTheMapFollowsEachRelease(t *testing.T) {
	home, teams := routes.Group{Paths: []string{"/"}}, routes.Group{Paths: []string{"/teams/[id]"}}
	s := &sites{folder: t.TempDir()}
	s.use(routes.Map{"home": home})
	if err := saveJSON(filepath.Join(s.folder, "bbb.json"), routes.Map{"home": home, "teams": teams}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.folder, "broken.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}

	r := &running{newApp: newVersion("new"), oldApp: newVersion("old"), hc: health.New(nil)}
	r.moved = func() { s.follow(r.current.Load().New.Commit) }
	ship := func(commit, want string) {
		t.Helper()
		r.use(t.Context(), api.Versions{New: api.Version{Commit: commit, Port: 1}, Old: api.Version{Commit: "old", Port: 1}})
		if got := s.now.Load().table.Feature("/teams/SEA"); got != want {
			t.Errorf("after %s: /teams/SEA is in %q, want %q", commit, got, want)
		}
	}
	ship("aaa", "other") // no map for this one
	ship("bbb", "teams")
	ship("broken", "teams") // keeps the last good map
	if len(s.now.Load().features) != 2 {
		t.Errorf("features = %v", s.now.Load().features)
	}
}
