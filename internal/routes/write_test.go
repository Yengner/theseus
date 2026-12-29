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
		App:      "gametime",
		Health:   "/",
		Build:    fingerprint.Settings{EnvFile: ".env.build", Args: []string{"NEXT_PUBLIC_API_URL"}},
		Run:      fingerprint.Settings{EnvFile: ".env.run", Args: []string{"DATABASE_URL"}},
		Features: map[string]fingerprint.Feature{"home": {Entry: []string{"app/page.tsx"}}},
	}

	path := filepath.Join(t.TempDir(), "theseus.yaml")
	if err := os.WriteFile(path, []byte(Write(cfg)), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := fingerprint.LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Health != cfg.Health {
		t.Errorf("health = %q, want %q", got.Health, cfg.Health)
	}
	if !reflect.DeepEqual(got.Build, cfg.Build) {
		t.Errorf("build = %v, want %v", got.Build, cfg.Build)
	}
	if !reflect.DeepEqual(got.Run, cfg.Run) {
		t.Errorf("run = %v, want %v", got.Run, cfg.Run)
	}
}
