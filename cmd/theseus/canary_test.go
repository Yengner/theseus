package main

import (
	"slices"
	"testing"
)

func TestTakeReason(t *testing.T) {
	rest, why, err := takeReason([]string{"ship", "gametime", "--despite", "stats API is down"}, "--despite")
	if err != nil || why != "stats API is down" || !slices.Equal(rest, []string{"ship", "gametime"}) {
		t.Errorf("got %q, %q, %v", rest, why, err)
	}
	both := []string{"ship", "--despite", "stats API is down", "--unchecked", "GitHub is down"}
	rest, why, err = takeReason(both, "--despite")
	if err != nil || why != "stats API is down" || !slices.Equal(rest, []string{"ship", "--unchecked", "GitHub is down"}) {
		t.Errorf("with both: %q, %q, %v", rest, why, err)
	}
	if rest, why, err := takeReason([]string{"ship"}, "--despite"); err != nil || why != "" || len(rest) != 1 {
		t.Errorf("a normal ship: %q, %q, %v", rest, why, err)
	}
	for _, bad := range [][]string{
		{"ship", "--despite"}, {"ship", "--despite", " "}, {"ship", "--despite", "--unchecked", "x"},
		{"pins", "--despite", "x"}, {"--despite", "x"},
	} {
		if _, _, err := takeReason(bad, "--despite"); err == nil {
			t.Errorf("%q should be refused", bad)
		}
	}
}
