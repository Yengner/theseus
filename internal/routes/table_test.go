package routes

import "testing"

func TestTable(t *testing.T) {
	table := NewTable(Map{
		"home":    {Paths: []string{"/"}},
		"reports": {Paths: []string{"/reports", "/reports/[id]", "/api/reports/views/[id]"}},
		"archive": {Paths: []string{"/reports/archive"}},
		"docs":    {Paths: []string{"/docs/[...page]"}},
		"shop":    {Paths: []string{"/shop/[[...filter]]"}},
	})
	tests := []struct{ path, want string }{
		{"/", "home"},
		{"/reports", "reports"},
		{"/reports/", "reports"},
		{"/reports/42", "reports"},
		{"/reports/archive", "archive"}, // exact beats [id]
		{"/reports/42/more", "other"},
		{"/reports-new", "other"},
		{"/api/reports/views/7", "reports"},
		{"/docs", "other"},
		{"/docs/a/b", "docs"},
		{"/shop", "shop"},
		{"/shop/red/large", "shop"},
		{"/_next/static/app.js", "other"},
	}
	for _, tt := range tests {
		if got := table.Feature(tt.path); got != tt.want {
			t.Errorf("%s: got %s, want %s", tt.path, got, tt.want)
		}
	}
}
