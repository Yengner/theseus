package routes

import (
	"slices"
	"testing"

	"github.com/Yengner/theseus/internal/fingerprint"
)

func TestSplitScoring(t *testing.T) {
	const page = "app/games/[id]/scoring/page.tsx"
	files := fakeRepo{"app/games/page.tsx": "games", page: "scoring", "app/games/[id]/scoring/form.tsx": "form"}
	cfg := &fingerprint.Config{Features: map[string]fingerprint.Feature{"games": {Entry: []string{"app/games/"}, Shared: true}}}
	if err := Split(cfg, files, "scoring", "/games/[id]/scoring"); err != nil {
		t.Fatal(err)
	}
	if !cfg.Features["scoring"].Shared {
		t.Fatal("split lost the shared flag")
	}
	if problems := Check(cfg, files); len(problems) != 0 {
		t.Fatal(problems)
	}
	if got := NewMap(cfg, files)["scoring"].Paths; !slices.Equal(got, []string{"/games/[id]/scoring"}) {
		t.Fatal(got)
	}
	scan := fingerprint.NewScanner(cfg, files)
	games, err := scan.Feature("games")
	if err != nil {
		t.Fatal(err)
	}
	if len(games.Files) != 1 || games.Files["app/games/page.tsx"] != "games" {
		t.Fatal(games.Files)
	}
	scoring, err := scan.Feature("scoring")
	if err != nil {
		t.Fatal(err)
	}
	if len(scoring.Files) != 2 || scoring.Files[page] != "scoring" {
		t.Fatal(scoring.Files)
	}
	if Split(cfg, files, "games", "/games") == nil || Split(cfg, files, "missing", "/missing") == nil {
		t.Fatal("accepted duplicate name or unknown address")
	}
}

func TestUpdateKeepsCustomGroups(t *testing.T) {
	const details = "app/games/details/page.tsx"
	files := fakeRepo{"app/games/page.tsx": "", details: "", "app/teams/page.tsx": ""}
	cfg := &fingerprint.Config{App: "gametime", Features: map[string]fingerprint.Feature{
		"custom": {Entry: []string{details, "app/removed/"}, Shared: true},
		"gone":   {Entry: []string{"app/gone/"}},
	}}
	changes, err := Update(cfg, files, "")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.IsSorted(changes) || len(changes) == 0 {
		t.Fatal(changes)
	}
	if _, ok := cfg.Features["gone"]; ok {
		t.Fatal("kept empty feature")
	}
	if !cfg.Features["custom"].Shared || !slices.Equal(cfg.Owners(details), []string{"custom"}) {
		t.Fatal(cfg.Features)
	}
	if problems := Check(cfg, files); len(problems) != 0 {
		t.Fatal(problems)
	}
	if changes, err := Update(cfg, files, ""); err != nil || len(changes) != 0 {
		t.Fatalf("second update: %v %v", changes, err)
	}
}

func TestDraftHealthWithoutLogin(t *testing.T) {
	cfg, err := Draft("gametime", fakeRepo{"app/page.tsx": ""}, "")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Health != "/" {
		t.Errorf("health = %q, want /", cfg.Health)
	}
}
