package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Yengner/theseus/internal/api"
)

func TestFreshState(t *testing.T) {
	pair := api.Versions{
		New: api.Version{Commit: "b", Port: 3001},
		Old: api.Version{Commit: "a", Port: 3002},
	}
	for _, tt := range []struct {
		name      string
		age       int
		running   api.Versions
		wantError bool
	}{
		{"recent", 10, pair, false},
		{"stale", 11, pair, true},
		{"missing versions", 0, api.Versions{}, true},
		{"incomplete pair", 0, api.Versions{New: pair.New}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				json.NewEncoder(w).Encode(api.AppState{SecondsAgo: tt.age, Router: api.RouterReport{Running: tt.running}})
			}))
			defer hub.Close()
			client := api.NewClient(hub.URL, "")
			_, err := freshState(t.Context(), client, "shop")
			if (err != nil) != tt.wantError {
				t.Fatalf("freshState returned %v", err)
			}
		})
	}
}

func TestWaitForCancelsProbe(t *testing.T) {
	err := waitFor(t.Context(), 10*time.Millisecond, "timed out", func(ctx context.Context) bool {
		<-ctx.Done()
		return false
	})
	if err == nil || err.Error() != "timed out" {
		t.Fatalf("got %v", err)
	}
}

func TestFreePortSkipsSavedAndUnreportedCopies(t *testing.T) {
	// Leave only 3020 outside the hub's saved list. The first copy just took it.
	hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/ports" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}
		var ports []int
		for port := 3001; port < 3020; port++ {
			ports = append(ports, port)
		}
		json.NewEncoder(w).Encode(ports)
	}))
	defer hub.Close()
	client := api.NewClient(hub.URL, "")
	if port, err := freePort(t.Context(), client, 3020); err == nil || port != 0 {
		t.Errorf("all ports are reserved, got port %d and error %v", port, err)
	}
}

// fakeProgram puts a pretend gh or docker first on the PATH, and returns the folder it runs in.
func fakeProgram(t *testing.T, name, script string) (dir string) {
	t.Helper()
	dir = t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return dir
}

func TestShipRulesComeFromMain(t *testing.T) {
	const features = "features:\n  home: {entry: [app/page.tsx]}\n"
	const strict = "ship: {branch: main, check: check}\n" + features
	onMain := func(yaml, compare string) string {
		// GitHub breaks its base64 into lines
		text := strings.ReplaceAll(base64.StdEncoding.EncodeToString([]byte(yaml)), "a", "a\\n")
		return `case "$2" in
*/contents/theseus.yaml) cat <<'END'
{"content":"` + text + `"}
END
;;
*/compare/main...*) echo '{"status":"` + compare + `"}' ;;
*/check-runs*) echo '{"total_count":1,"check_runs":[{"status":"completed","conclusion":"success"}]}' ;;
*) exit 1 ;;
esac`
	}
	for name, tt := range map[string]struct{ gh, unchecked, wantErr, wantOut string }{
		"merged":                    {gh: onMain(strict, "behind"), wantOut: `"check" passed`},
		"a branch without rules":    {gh: onMain(strict, "ahead"), wantErr: "Merge it first"},
		"main has no rules":         {gh: onMain(features, "ahead"), wantOut: "has no ship rules"},
		"main has no theseus.yaml":  {gh: "echo 'gh: Not Found (HTTP 404)' >&2; exit 1", wantErr: "there's no theseus.yaml"},
		"main's file can't be read": {gh: onMain("ship: [", "behind"), wantErr: "theseus.yaml on GitHub"},
		"GitHub is down":            {gh: "echo 'HTTP 502' >&2; exit 1", wantErr: "not safe to ship"},
		"a person takes the blame":  {gh: "exit 1", unchecked: "GitHub is down", wantOut: "GitHub is down"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := fakeProgram(t, "gh", tt.gh)
			// This branch deleted the rules from its own theseus.yaml.
			if err := os.WriteFile(filepath.Join(dir, "theseus.yaml"), []byte(features), 0o644); err != nil {
				t.Fatal(err)
			}
			t.Chdir(dir)
			s := &shipping{project: &project{root: dir}, full: "8a1baf1d02c3", unchecked: tt.unchecked}
			var out bytes.Buffer
			err := s.askGitHub(t.Context(), &out)
			if tt.wantErr == "" && err != nil || tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Errorf("got error %v, want %q", err, tt.wantErr)
			}
			if !strings.Contains(out.String(), tt.wantOut) {
				t.Errorf("got %q, want %q", &out, tt.wantOut)
			}
		})
	}
}

func TestDeleteOldImages(t *testing.T) {
	dir := fakeProgram(t, "docker", `cd "$(dirname "$0")"
echo "$*" >> asked
case "$*" in
"image ls "*) printf 'ccc\nbbb\naaa\nused\n' ;;
*:used) echo "a container is using it" >&2; exit 1 ;;
esac`)
	s := &shipping{app: copyOf{image: "gametime:ccc"}}
	var out bytes.Buffer
	s.deleteOldImages(t.Context(), &out, api.Versions{New: api.Version{Commit: "ccc"}, Old: api.Version{Commit: "bbb"}})

	asked, err := os.ReadFile(filepath.Join(dir, "asked"))
	if err != nil {
		t.Fatal(err)
	}
	list, rest, _ := strings.Cut(string(asked), "\n")
	if !strings.Contains(list, "reference=gametime:*") || !strings.Contains(list, "label=theseus.commit") {
		t.Errorf("it could see images that aren't this app's: %s", list)
	}
	if want := "image rm gametime:aaa\nimage rm gametime:used\n"; rest != want {
		t.Errorf("got %q, want %q", rest, want)
	}
	if !strings.Contains(out.String(), "deleted aaa") || !strings.Contains(out.String(), "kept used") {
		t.Errorf("output: %s", &out)
	}
}
