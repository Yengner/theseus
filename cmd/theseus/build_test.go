package main

import (
	"maps"
	"os"
	"path/filepath"
	"testing"
)

func TestReadSettings(t *testing.T) {
	file := filepath.Join(t.TempDir(), ".env.local")
	text := "# settings\nPUBLIC_URL=\"https://example.com/?a=b\"\nPUBLIC_KEY = abc\nPRIVATE_KEY=secret\nEMPTY=\n"
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := readSettings(file, []string{"PUBLIC_URL", "PUBLIC_KEY"})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"PUBLIC_URL": "https://example.com/?a=b", "PUBLIC_KEY": "abc"}
	if !maps.Equal(got, want) { // PRIVATE_KEY must not be here
		t.Errorf("got %v, want %v", got, want)
	}

	for _, name := range []string{"EMPTY", "MISSING"} {
		if _, err := readSettings(file, []string{name}); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}
