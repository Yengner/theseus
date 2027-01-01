package lane

import (
	"testing"

	"github.com/Yengner/theseus/internal/fingerprint"
)

func app(change func(*fingerprint.Config)) Version {
	c := &fingerprint.Config{
		App: "gametime",
		Lanes: fingerprint.LaneRules{
			NoShip:  []string{"*.md", "tests/"},
			Careful: []string{"worker/schema.sql", ".github/"},
		},
		Features: map[string]fingerprint.Feature{
			"home": {Entry: []string{"home.tsx"}}, "scoring": {Entry: []string{"scoring.tsx"}},
			"login": {Entry: []string{"login.tsx"}, Shared: true},
		},
	}
	if change != nil {
		change(c)
	}
	return Version{
		Config: c,
		Users: map[string][]string{
			"home.tsx": {"home"}, "scoring.tsx": {"scoring"}, "login.tsx": {"login"}, "db.ts": {"home", "scoring"}, "help.md": {"home"},
		},
		Pages: map[string]string{"home.tsx": "/", "scoring.tsx": "/scoring", "login.tsx": "/login"},
	}
}

func TestPick(t *testing.T) {
	for name, tt := range map[string]struct {
		files []string
		want  Lane
	}{
		"nothing":                         {nil, NoShip},
		"docs and tests":                  {[]string{"README.md", "tests/a.ts"}, NoShip},
		"docs that a page uses":           {[]string{"help.md"}, Quick},
		"one feature":                     {[]string{"scoring.tsx", "README.md"}, Quick},
		"two features":                    {[]string{"scoring.tsx", "home.tsx"}, Standard},
		"a file two features use":         {[]string{"db.ts"}, Standard},
		"packages, so nobody knows":       {[]string{"package.json"}, Standard},
		"a shared feature":                {[]string{"login.tsx"}, Careful},
		"the database":                    {[]string{"scoring.tsx", "worker/schema.sql"}, Careful},
		"the checks themselves":           {[]string{".github/workflows/check.yaml"}, Careful},
		"theseus.yaml, with the same app": {[]string{"theseus.yaml"}, Careful},
	} {
		if got, why := Pick(tt.files, nil, app(nil), app(nil)); got != tt.want {
			t.Errorf("%s: got %s, want %s: %v", name, got, tt.want, why)
		}
	}
}

func TestAChangeCantLoosenItsOwnRules(t *testing.T) {
	loose := app(func(c *fingerprint.Config) {
		c.Lanes = fingerprint.LaneRules{NoShip: []string{"worker/", "theseus.yaml"}}
	})
	if got, _ := Pick([]string{"worker/schema.sql"}, nil, app(nil), loose); got != Careful {
		t.Errorf("got %s, want careful, from the rules before the change", got)
	}
	if got, _ := Pick([]string{"theseus.yaml"}, nil, app(nil), loose); got != Careful {
		t.Errorf("got %s for new rules, want careful", got)
	}
}

func TestPagesThatComeAndGo(t *testing.T) {
	added := app(func(c *fingerprint.Config) { c.Features["teams"] = fingerprint.Feature{Entry: []string{"teams.tsx"}} })
	added.Users["teams.tsx"], added.Pages["teams.tsx"] = []string{"teams"}, "/teams"
	files := []string{"teams.tsx", "theseus.yaml"}
	if got, why := Pick(files, nil, app(nil), added); got != Standard {
		t.Errorf("new page: got %s, want standard: %v", got, why)
	}
	if got, _ := Pick(files, nil, added, app(nil)); got != Careful {
		t.Errorf("a feature removed from theseus.yaml: got %s, want careful", got)
	}
	if got, _ := Pick([]string{"teams.tsx"}, nil, added, app(nil)); got != Standard {
		t.Errorf("removed page: got %s, want standard", got)
	}
}

func TestANewFeatureCantTakeTheLoginPage(t *testing.T) {
	before, after := app(nil), app(nil)
	before.Config.Features["login"] = fingerprint.Feature{Entry: []string{"log/"}, Shared: true}
	after.Config.Features["login"] = before.Config.Features["login"]
	before.Pages["log/in.tsx"], after.Pages["log/in.tsx"] = "/login", "/login"
	after.Config.Features["x"] = fingerprint.Feature{Entry: []string{"log/in.tsx"}}
	if got, _ := Pick([]string{"theseus.yaml"}, nil, before, after); got != Careful {
		t.Errorf("got %s, want careful", got)
	}
}

func TestYouCanOnlyAskForMore(t *testing.T) {
	for _, tt := range []struct {
		file, message string
		want          Lane
	}{
		{"scoring.tsx", "Fix a typo", Quick},
		{"scoring.tsx", "Clean up\n\nLane: careful, because it deletes old games", Careful},
		{"scoring.tsx", "lane: STANDARD.", Standard},
		{"scoring.tsx", "Lane: carefull", Careful}, // a typo is safe
		{"scoring.tsx", "Lane:", Careful},
		{"scoring.tsx", "The fast lane: quick", Quick}, // not at the start of the line
		{"worker/schema.sql", "Lane: no-ship", Careful},
		{"worker/schema.sql", "Lane: quick, trust me", Careful},
	} {
		if got, why := Pick([]string{tt.file}, Asked(tt.message), app(nil), app(nil)); got != tt.want {
			t.Errorf("%s with %q: got %s, want %s: %v", tt.file, tt.message, got, tt.want, why)
		}
	}
}
