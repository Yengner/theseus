package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const laneYAML = `app: demo
lanes:
  no_ship: ["*.md"]
  careful: ["schema.sql"]
features:
  home: {entry: ["app/page.tsx"]}
  teams: {entry: ["app/teams/"]}
`

// Every step is a real commit in a real Git repo.
func TestLaneReadsTheLastCommit(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	git := func(args ...string) {
		t.Helper()
		args = append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	message := "change"
	commit := func(files map[string]string) {
		t.Helper()
		for name, text := range files {
			path := filepath.Join(dir, name)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		git("add", "-A")
		git("commit", "-qm", message)
	}
	git("init", "-q")
	commit(map[string]string{
		"theseus.yaml": laneYAML, "README.md": "hi", "schema.sql": "",
		"app/page.tsx": "home", "app/teams/page.tsx": "teams",
	})
	git("tag", "start")

	for _, tt := range []struct {
		files map[string]string
		want  string
	}{
		{map[string]string{"README.md": "hello"}, "no-ship"},
		{map[string]string{"app/page.tsx": "new home"}, "quick"},
		{map[string]string{"app/teams/page.tsx": "new teams"}, "standard"}, // now two features
		{map[string]string{"schema.sql": "drop", "theseus.yaml": strings.Replace(laneYAML, "schema.sql", "x", 1)}, "careful"},
	} {
		commit(tt.files)
		var out bytes.Buffer
		if err := run([]string{"lane", "start"}, &out); err != nil {
			t.Fatal(err)
		}
		if got, _, _ := strings.Cut(out.String(), "\n"); got != tt.want {
			t.Errorf("got %s, want %s:\n%s", got, tt.want, &out)
		}
	}
	git("reset", "-q", "--hard", "start")
	message = "Tidy home\n\nLane: careful, because it deletes data"
	commit(map[string]string{"app/page.tsx": "delete"})
	var out bytes.Buffer
	if err := run([]string{"lane", "start"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.String(), "careful\n") {
		t.Errorf("the commit asked for careful, but got:\n%s", &out)
	}
}
