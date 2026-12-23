package fingerprint

import (
	"fmt"
	"slices"
	"testing"
)

// fakeSource is a set of files in memory. Its "hash" is just the contents.
type fakeSource map[string]string

func (f fakeSource) Blobs() map[string]string { return f }

func (f fakeSource) Read(path string) ([]byte, error) {
	code, ok := f[path]
	if !ok {
		return nil, fmt.Errorf("no file %s", path)
	}
	return []byte(code), nil
}

var testConfig = &Config{
	Aliases: map[string]string{"@/": "src/"},
	Features: map[string]Feature{
		"recap": {Entry: []string{"src/app/recap/page.tsx"}},
		"sync":  {Entry: []string{"src/app/api/sync/"}},
	},
}

func testApp() fakeSource {
	return fakeSource{
		"src/app/recap/page.tsx":        `import { week } from '@/lib/dates'; import React from 'react'`,
		"src/app/api/sync/route.ts":     `import { pull } from './pull'`,
		"src/app/api/sync/pull.ts":      `export const pull = 1`,
		"src/app/api/sync/pull.test.ts": `test 1`,
		"src/lib/dates.ts":              `import { pad } from './format'`,
		"src/lib/format.ts":             `import { week } from './dates'`, // a circle
	}
}

func mustPrint(t *testing.T, src Source, feature string) Print {
	t.Helper()
	p, err := NewScanner(testConfig, src).Feature(feature)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestSharedCodeChangesTheFingerprint(t *testing.T) {
	before, after := testApp(), testApp()
	after["src/lib/format.ts"] += " // edited" // recap imports this through dates.ts

	old, now := mustPrint(t, before, "recap"), mustPrint(t, after, "recap")
	if old.Hash == now.Hash {
		t.Error("recap should change when shared code changes")
	}
	if got, want := Diff(old, now), []string{"src/lib/format.ts"}; !slices.Equal(got, want) {
		t.Errorf("diff = %v, want %v", got, want)
	}
	if mustPrint(t, before, "sync").Hash != mustPrint(t, after, "sync").Hash {
		t.Error("sync should not change, it doesn't use format.ts")
	}
}

func TestSameFilesGiveTheSameFingerprint(t *testing.T) {
	want := mustPrint(t, testApp(), "recap").Hash
	for range 50 {
		if got := mustPrint(t, testApp(), "recap").Hash; got != want {
			t.Fatalf("hash = %s, want %s", got, want)
		}
	}
}

func TestRenameChangesTheFingerprint(t *testing.T) {
	after := testApp()
	after["src/app/api/sync/route.ts"] = `import { pull } from './fetch'`
	after["src/app/api/sync/fetch.ts"] = after["src/app/api/sync/pull.ts"]
	delete(after, "src/app/api/sync/pull.ts")
	if mustPrint(t, testApp(), "sync").Hash == mustPrint(t, after, "sync").Hash {
		t.Error("sync should change when a file is renamed")
	}
}

func TestTestsDoNotCount(t *testing.T) {
	after := testApp()
	after["src/app/api/sync/pull.test.ts"] = "test 2"
	if mustPrint(t, testApp(), "sync").Hash != mustPrint(t, after, "sync").Hash {
		t.Error("editing a test should not change sync")
	}
}

func TestMissingFeatureHasNoHash(t *testing.T) {
	if p := mustPrint(t, fakeSource{}, "recap"); p.Hash != "" {
		t.Errorf("hash = %q, want empty", p.Hash)
	}
}
