package main

import (
	"strings"
	"testing"

	"github.com/Yengner/theseus/internal/routes"
)

func TestReportSeesTroubleOnOld(t *testing.T) {
	features := routes.Map{"leads": {}, "reports": {}, "campaigns": {}}
	pins := &pinList{}
	pins.features.Store(&[]string{"leads", "reports"})

	visits, oldVisits := newTracker(), newTracker()
	for range minVisits {
		visits.add("campaigns", 200)
		oldVisits.add("leads", 500) // both features on old are failing
		oldVisits.add("reports", 500)
	}

	r := newReport(features, visits, oldVisits, pins, newRescuer(nil), &version{}, &version{})
	for _, f := range r.Features {
		failing := strings.Contains(f.Trouble, "on old")
		if want := f.Name != "campaigns"; failing != want {
			t.Errorf("%s: trouble = %q", f.Name, f.Trouble)
		}
		if f.Visits != minVisits {
			t.Errorf("%s: %d visits, want %d", f.Name, f.Visits, minVisits)
		}
	}
}
