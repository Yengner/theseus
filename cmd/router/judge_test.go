package main

import "testing"

func TestJudge(t *testing.T) {
	const normal = 0.01 // 1 visit in 100 usually fails

	tests := []struct {
		name            string
		feature, others counts
		want            bool
	}{
		{"all fine", counts{100, 1}, counts{500, 5}, false},
		{"one of two failed", counts{2, 1}, counts{500, 5}, false},
		{"a little worse", counts{100, 5}, counts{500, 5}, false},
		{"reports is broken", counts{100, 40}, counts{500, 5}, true},
		{"everything is broken", counts{100, 40}, counts{500, 200}, false},
		{"nobody uses the rest", counts{100, 40}, counts{0, 0}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, why := judge(tt.feature, tt.others, normal)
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

	own, others := tr.totals("reports")
	if own != (counts{3, 1}) || others != (counts{1, 0}) {
		t.Errorf("got %v and %v, want {3 1} and {1 0}", own, others)
	}

	for range slots { // a minute goes by
		tr.rotate()
	}
	if own, _ := tr.totals("reports"); own != (counts{}) {
		t.Errorf("after a minute got %v, want nothing", own)
	}
}
