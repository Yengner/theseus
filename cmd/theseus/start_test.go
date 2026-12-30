package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestAddService(t *testing.T) {
	dir := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Fatal(string(out))
	}
	yaml := "app: GameTime\nfeatures:\n  home:\n    entry: [src/app/page.tsx]\n"
	if err := os.WriteFile(filepath.Join(dir, "theseus.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)

	for typed, want := range map[string]string{
		"ship":                   "ship gametime",
		"ship deepvisor":         "ship deepvisor",
		"pin scoring broken":     "pin gametime scoring broken",
		"pin gametime scoring x": "pin gametime scoring x",
		"check":                  "check",
		"help":                   "help",
	} {
		if got := addService(context.Background(), strings.Fields(typed)); !slices.Equal(got, strings.Fields(want)) {
			t.Errorf("%s: got %q, want %q", typed, got, want)
		}
	}

	t.Chdir(t.TempDir()) // outside an app, there's nothing to fill in
	if got := addService(context.Background(), []string{"ship"}); len(got) != 1 {
		t.Errorf("got %q outside an app", got)
	}
}
