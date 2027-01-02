package main

import "testing"

func TestJudge(t *testing.T) {
	const normal = 0.01 // 1 visit in 100 usually fails

	tests := []struct {
		name    string
		feature counts
		want    bool
	}{
		{"all fine", counts{100, 1}, false},
		{"one of two failed", counts{2, 1}, false},
		{"a little worse", counts{100, 5}, false},
		{"broken", counts{100, 40}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, why := judge(tt.feature, normal)
			if got != tt.want {
				t.Errorf("got %v (%s), want %v", got, why, tt.want)
			}
		})
	}
}

func TestTracker(t *testing.T) {
	tr := newTracker()
	tr.add("reports", 200)
	tr.add("reports", 500)
	tr.add("reports", 404) // a wrong address isn't the app's fault
	tr.add("campaigns", 200)

	if got := tr.total("reports"); got != (counts{3, 1}) {
		t.Errorf("got %v, want {3 1}", got)
	}
	if got := tr.total("nobody"); got != (counts{}) {
		t.Errorf("got %v for a feature without visits", got)
	}

	for range slots { // a minute goes by
		tr.rotate()
	}
	if got := tr.total("reports"); got != (counts{}) {
		t.Errorf("after a minute got %v, want nothing", got)
	}
}
