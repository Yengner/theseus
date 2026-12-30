package routes

import (
	"slices"
	"testing"

	"github.com/Yengner/theseus/internal/fingerprint"
)

func TestAddress(t *testing.T) {
	tests := []struct{ file, want string }{
		{"src/app/page.tsx", "/"},
		{"app/pricing/page.jsx", "/pricing"},
		{"src/app/(root)/reports/details/page.tsx", "/reports/details"},
		{"src/app/api/reports/views/[id]/route.ts", "/api/reports/views/[id]"},
		{"src/app/api/reports/pdf/route.tsx", "/api/reports/pdf"},
		{"src/app/@modal/login/page.tsx", "/login"},
		{"src/app/feed/(.)photo/page.tsx", ""},
		{"src/app/_drafts/page.tsx", ""},
		{"src/app/reports/layout.tsx", ""},
		{"src/app/reports/route.test.ts", ""},
		{"src/modules/reports/page.tsx", ""},
	}
	for _, tt := range tests {
		if got, _ := address(tt.file); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.file, got, tt.want)
		}
	}
}

func TestCheck(t *testing.T) {
	files := map[string]string{
		"src/app/reports/page.tsx":         "",
		"src/app/reports/details/page.tsx": "",
		"src/app/leads/page.tsx":           "",
	}
	cfg := &fingerprint.Config{Features: map[string]fingerprint.Feature{
		"reports": {Entry: []string{"src/app/reports/"}},
		"details": {Entry: []string{"src/app/reports/details/"}},
		"copy":    {Entry: []string{"src/app/reports/details/"}}, // the same folder twice isn't fine
		"ghost":   {Entry: []string{"src/app/ghost/"}},
	}}
	want := []string{
		"/leads is in no feature (src/app/leads/page.tsx)",
		"/reports/details is in copy and details",
		"ghost lists src/app/ghost/, which doesn't exist",
	}
	if got := Check(cfg, files); !slices.Equal(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}
