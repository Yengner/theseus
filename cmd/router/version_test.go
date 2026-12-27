package main

import "testing"

func TestChoose(t *testing.T) {
	tests := []struct {
		name         string
		path         string
		newUp, oldUp bool
		want         string
	}{
		{"normal page", "/campaigns", true, true, "new"},
		{"pinned page", "/reports", true, true, "old"},
		{"new crashed", "/campaigns", false, true, "old"},
		{"old crashed, normal page", "/campaigns", true, false, "new"},
		{"old crashed, pinned page", "/reports", true, false, "nobody"},
		{"both crashed", "/campaigns", false, false, "nobody"},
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
