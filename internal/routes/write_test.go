package routes

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Yengner/theseus/internal/fingerprint"
)

func TestWritePreservesAppSettings(t *testing.T) {
	cfg := &fingerprint.Config{
		App:    "gametime",
		Ship:   fingerprint.ShipRules{Branch: "main", Check: "check"},
		Health: "/",
		Build:  fingerprint.Settings{EnvFile: ".env.build", Args: []string{"NEXT_PUBLIC_API_URL"}},
		Run:    fingerprint.Settings{EnvFile: ".env.run", Args: []string{"DATABASE_URL"}},
		Lanes:  fingerprint.LaneRules{NoShip: []string{"*.md"}, Careful: []string{".github/"}},
		Features: map[string]fingerprint.Feature{
			"home": {
				Entry: []string{"app/page.tsx"},
			},
			"auth": {
				Shared: true,
				Entry:  []string{"src/app/login/"},
				Try:    []string{"/login"},
			},
		},
	}

	path := filepath.Join(t.TempDir(), "theseus.yaml")
	if err := os.WriteFile(path, []byte(Write(cfg)), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := fingerprint.LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Ship != cfg.Ship {
		t.Errorf("ship = %v, want %v", got.Ship, cfg.Ship)
	}
	if got.Health != cfg.Health {
		t.Errorf("health = %q, want %q", got.Health, cfg.Health)
	}
	if !reflect.DeepEqual(got.Build, cfg.Build) {
		t.Errorf("build = %v, want %v", got.Build, cfg.Build)
	}
	if !reflect.DeepEqual(got.Lanes, cfg.Lanes) {
		t.Errorf("lanes = %v, want %v", got.Lanes, cfg.Lanes)
	}
	if !reflect.DeepEqual(got.Run, cfg.Run) {
		t.Errorf("run = %v, want %v", got.Run, cfg.Run)
	}
	if !reflect.DeepEqual(got.Features, cfg.Features) {
		t.Errorf("features = %v, want %v", got.Features, cfg.Features)
	}
}

func TestShipRulesNeedBothFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "theseus.yaml")
	for _, field := range []string{"branch: main", "check: check"} {
		yaml := "ship:\n  " + field + "\nfeatures:\n  home:\n    entry: [app/page.tsx]\n"
		if err := os.WriteFile(path, []byte(yaml), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := fingerprint.LoadConfig(path); err == nil {
			t.Errorf("accepted ship with just %s", field)
		}
	}
}
