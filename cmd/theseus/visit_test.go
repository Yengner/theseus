package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestVisitOpensEveryPage(t *testing.T) {
	status := map[string]int{"/": 200, "/teams/7": 200, "/account": 307}
	visits := map[string]int{}
	app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		visits[r.URL.Path]++
		code, ok := status[r.URL.Path]
		if !ok {
			code = 404
		}
		w.WriteHeader(code)
	}))
	defer app.Close()
	u, err := url.Parse(app.URL)
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	t.Chdir(dir)
	save := func(yaml string) {
		t.Helper()
		for name, text := range map[string]string{
			"theseus.yaml": yaml, "app/page.tsx": "", "app/teams/[id]/page.tsx": "", "app/account/page.tsx": "",
		} {
			path := filepath.Join(dir, name)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "x"}} {
			if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
		}
	}
	visit := func() (string, error) {
		var out bytes.Buffer
		err := run([]string{"visit", u.Port()}, &out)
		return out.String(), err
	}
	const yaml = `app: demo
features:
  home: {entry: ["app/page.tsx"]}
  account: {entry: ["app/account/"]}
  teams: {entry: ["app/teams/"], try: ["/teams/7"]}
`
	save(yaml)
	out, err := visit()
	if err != nil {
		t.Errorf("everything works, but got %v:\n%s", err, out)
	}
	if visits["/teams/7"] == 0 || !strings.Contains(out, "only saw the login check") {
		t.Errorf("visited %v:\n%s", visits, out)
	}

	status["/teams/7"] = 500
	if out, err := visit(); err == nil || !strings.Contains(out, "/teams/7  500  BROKEN") {
		t.Errorf("teams is broken, but got %v:\n%s", err, out)
	}

	status["/teams/7"] = 200
	save(strings.Replace(yaml, `, try: ["/teams/7"]`, "", 1))
	if out, err := visit(); err == nil || !strings.Contains(out, "NOT CHECKED") {
		t.Errorf("nobody opened teams, but got %v:\n%s", err, out)
	}

	app.Close()
	if _, err := visit(); err == nil {
		t.Error("the copy is down, but visit passed")
	}
	if err := run([]string{"visit", "http://x"}, &bytes.Buffer{}); err == nil {
		t.Error("that isn't a port, but visit passed")
	}
}
