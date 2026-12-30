package github

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeGH puts a pretend gh first on the PATH. It runs script instead of asking GitHub.
func fakeGH(t *testing.T, script string) (dir string) {
	t.Helper()
	dir = t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return dir
}

func check(t *testing.T, err error, want string) {
	t.Helper()
	if want == "" && err != nil {
		t.Errorf("got %v, want no error", err)
	}
	if want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
		t.Errorf("got %v, want %q", err, want)
	}
}

func TestOnBranch(t *testing.T) {
	tests := map[string]struct{ script, want string }{
		"newest on main":    {`echo '{"status":"identical"}'`, ""},
		"older, but merged": {`echo '{"status":"behind"}'`, ""},
		"not merged":        {`echo '{"status":"ahead"}'`, "Merge it first"},
		"split from main":   {`echo '{"status":"diverged"}'`, "Merge it first"},
		"never pushed":      {`echo 'gh: Not Found (HTTP 404)' >&2; exit 1`, "doesn't have commit"},
		"GitHub is down":    {`echo 'gh: Bad Gateway (HTTP 502)' >&2; exit 1`, "not safe to ship"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dir := fakeGH(t, tt.script)
			check(t, OnBranch(context.Background(), dir, "8a1baf1d02c3", "main"), tt.want)
		})
	}
}

func TestWaitForCheck(t *testing.T) {
	previous := askEvery
	t.Cleanup(func() { askEvery = previous })
	askEvery = time.Millisecond
	const (
		passed  = `{"status":"completed","conclusion":"success"}`
		failed  = `{"status":"completed","conclusion":"failure","html_url":"https://example.com/run"}`
		skipped = `{"status":"completed","conclusion":"skipped"}`
		running = `{"status":"in_progress","conclusion":null}`
	)
	say := func(runs string) string { return `echo '{"check_runs":[` + runs + `]}'` }

	tests := map[string]struct{ script, want string }{
		"passed":             {say(passed), ""},
		"cancelled":          {say(`{"status":"completed","conclusion":"cancelled"}`), "cancelled"},
		"incomplete results": {`echo '{"total_count":2,"check_runs":[` + passed + `]}'`, "only 1 of 2"},
		"failed":             {say(failed), "https://example.com/run"},
		"skipped":            {say(skipped), "skipped"},
		"one of two failed":  {say(passed + "," + failed), "failure"},
		"starts late, runs, then passes": {`
echo x >> asked
case $(wc -l < asked | tr -d ' ') in
1) ` + say("") + ` ;;
2) ` + say(running) + ` ;;
*) ` + say(passed) + ` ;;
esac`, ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dir := fakeGH(t, tt.script)
			check(t, WaitForCheck(context.Background(), dir, "8a1baf1d02c3", "check"), tt.want)
		})
	}
}
