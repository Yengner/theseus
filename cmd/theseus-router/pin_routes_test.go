package main

import (
	"testing"

	"github.com/Yengner/theseus/internal/routes"
)

func TestHas(t *testing.T) {
	pins := &pinList{}
	pins.features.Store(&[]string{"reports"})
	table := routes.NewTable(routes.Map{
		"reports":   {Paths: []string{"/reports", "/reports/details", "/api/reports/csv"}},
		"campaigns": {Paths: []string{"/campaigns", "/campaigns/reports/[id]"}},
	})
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
			if got := pins.has(table.Feature(tt.path)); got != tt.want {
				t.Errorf("%s: got %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}
