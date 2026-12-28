package hub

import (
	"slices"
	"testing"
)

func TestPins(t *testing.T) {
	h := newHub(t)

	// Each step runs in order against the same hub.
	steps := []struct {
		name   string
		change func(service, path, reason string) error
		path   string
		pins   []string
		events int
	}{
		{"pin reports", h.Pin, "/reports", []string{"/reports"}, 1},
		{"pin it again", h.Pin, "/reports", []string{"/reports"}, 1},
		{"pin another", h.Pin, "/api/reports", []string{"/api/reports", "/reports"}, 2},
		{"unpin reports", h.Unpin, "/reports", []string{"/api/reports"}, 3},
		{"unpin it again", h.Unpin, "/reports", []string{"/api/reports"}, 3},
	}
	for _, s := range steps {
		if err := s.change("deepvisor", s.path, "test"); err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
		pins, err := h.Pins("deepvisor")
		if err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
		if !slices.Equal(pins, s.pins) {
			t.Errorf("%s: pins = %v, want %v", s.name, pins, s.pins)
		}
		var events int
		if err := h.db.QueryRow(`SELECT count(*) FROM pin_events`).Scan(&events); err != nil {
			t.Fatal(err)
		}
		if events != s.events {
			t.Errorf("%s: %d events, want %d", s.name, events, s.events)
		}
	}
}

// If the record can't be saved, the pin must not change either.
func TestPinNeedsItsRecord(t *testing.T) {
	h := newHub(t)
	if _, err := h.db.Exec(`DROP TABLE pin_events`); err != nil {
		t.Fatal(err)
	}
	if err := h.Pin("deepvisor", "/reports", "test"); err == nil {
		t.Fatal("want an error")
	}
	pins, err := h.Pins("deepvisor")
	if err != nil {
		t.Fatal(err)
	}
	if len(pins) != 0 {
		t.Errorf("pins = %v, want none", pins)
	}
}
