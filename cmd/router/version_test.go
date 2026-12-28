package main

import "testing"

func TestChoose(t *testing.T) {
	tests := []struct {
		name         string
		path         bool
		newUp, oldUp bool
		want         string
	}{
		{"normal page", false, true, true, "new"},
		{"pinned page", true, true, true, "old"},
		{"new crashed", false, false, true, "old"},
		{"old crashed, normal page", false, true, false, "new"},
		{"old crashed, pinned page", true, true, false, "nobody"},
		{"both crashed", false, false, false, "nobody"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newApp, oldApp := &version{name: "new"}, &version{name: "old"}
			newApp.up.Store(tt.newUp)
			oldApp.up.Store(tt.oldUp)

			got := "nobody"
			if v := choose(tt.path, newApp, oldApp); v != nil {
				got = v.name
			}
			if got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}
