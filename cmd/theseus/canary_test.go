package main

import (
	"slices"
	"testing"
)

func TestTakeDespite(t *testing.T) {
	rest, why, err := takeDespite([]string{"ship", "gametime", "--despite", "stats API is down"})
	if err != nil || why != "stats API is down" || !slices.Equal(rest, []string{"ship", "gametime"}) {
		t.Errorf("got %q, %q, %v", rest, why, err)
	}
	if rest, why, err := takeDespite([]string{"ship"}); err != nil || why != "" || len(rest) != 1 {
		t.Errorf("a normal ship: %q, %q, %v", rest, why, err)
	}
	for _, bad := range [][]string{{"ship", "--despite"}, {"ship", "--despite", " "}, {"pins", "--despite", "x"}, {"--despite", "x"}} {
		if _, _, err := takeDespite(bad); err == nil {
			t.Errorf("%q should be refused", bad)
		}
	}
}
