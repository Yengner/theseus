package routes

import (
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/Yengner/theseus/internal/fingerprint"
)

// fakeRepo is a set of files in memory.
type fakeRepo map[string]string

func (f fakeRepo) Blobs() map[string]string { return f }
func (f fakeRepo) Read(path string) ([]byte, error) {
	code, ok := f[path]
	if !ok {
		return nil, fmt.Errorf("no file %s", path)
	}
	return []byte(code), nil
}

func TestDraft(t *testing.T) {
	repo := fakeRepo{
		"app/layout.tsx":                `fetch("/api/assistant")`,
		"app/campaigns/page.tsx":        `import { save } from "@/lib/save"; fetch("/api/assistant"); fetch("/api/sync")`,
		"app/dashboard/page.tsx":        `fetch("/api/sync")`,
		"app/integration/page.tsx":      "",
		"app/privacy/page.tsx":          "",
		"app/terms/page.tsx":            "",
		"app/api/drafts/route.ts":       "",
		"app/api/assistant/route.ts":    "",
		"app/api/sync/route.ts":         "",
		"app/api/integrations/route.ts": "",
		"lib/save.ts":                   "fetch(`/api/drafts/${id}`)",
		"app/(public)/page.tsx":         "",
		"app/(public)/pricing/page.tsx": "",
		"app/login/page.tsx":            "",
	}
	cfg, err := Draft("shop", repo, `{"paths": {"@/*": ["./*"]}}`)
	if err != nil {
		t.Fatal(err)
	}

	got := slices.Sorted(maps.Keys(cfg.Features))
	want := []string{
		"assistant", // the layout calls it, so it isn't only for campaigns
		"auth",
		"campaigns", // took in drafts, which nobody else calls
		"dashboard",
		"integrations", // took in integration
		"legal",        // privacy and terms
		"sync",         // two features call it
		"website",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
	var shared []string
	for _, name := range got {
		if cfg.Features[name].Shared {
			shared = append(shared, name)
		}
	}
	if want := []string{"assistant", "auth", "sync"}; !slices.Equal(shared, want) {
		t.Errorf("shared: got %v, want %v", shared, want)
	}
	if problems := Check(cfg, repo); len(problems) > 0 {
		t.Errorf("the draft fails its own check: %v", problems)
	}
}

func TestMerge(t *testing.T) {
	cfg := &fingerprint.Config{Features: map[string]fingerprint.Feature{
		"a": {Entry: []string{"a/"}},
		"b": {Entry: []string{"b/"}},
	}}
	if err := Merge(cfg, "both", "a", "typo"); err == nil {
		t.Error("want an error for a name that doesn't exist")
	}
	if len(cfg.Features) != 2 {
		t.Error("a failed merge should change nothing")
	}
	if err := Merge(cfg, "both", "a", "b"); err != nil {
		t.Fatal(err)
	}
	if got := cfg.Features["both"].Entry; len(cfg.Features) != 1 || !slices.Equal(got, []string{"a/", "b/"}) {
		t.Errorf("got %v", cfg.Features)
	}
}
