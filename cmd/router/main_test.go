package main

import "testing"

func TestUsesOld(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"/reports", true},
		{"/reports/details", true},
		{"/api/reports/csv", true},
		{"/", false},
		{"/campaigns", false},
		{"/reports-new", false},
		{"/campaigns/reports/1", false},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			if got := usesOld(tt.path); got != tt.want {
				t.Errorf("usesOld(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}
