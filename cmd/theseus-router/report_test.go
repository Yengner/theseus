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

func TestReportShowsASwitchInProgress(t *testing.T) {
	pins := &pinList{}
	pins.features.Store(&[]string{})
	rescues := newRescuer(nil)
	rescues.start("reports", "5 of 26 visits failed")

	r := newReport(routes.Map{"reports": {}}, newTracker(), newTracker(), pins, rescues, &version{}, &version{})
	if !r.Features[0].Switching {
		t.Error("ship can't tell that reports is being switched")
	}
}

func TestReportFollowsPeopleToOldWhenNewIsDown(t *testing.T) {
	pins := &pinList{}
	pins.features.Store(&[]string{}) // nothing is pinned, new just isn't answering
	oldVisits := newTracker()
	for range minVisits {
		oldVisits.add("scoring", 500)
	}
	newApp, oldApp := &version{}, &version{}
	oldApp.up.Store(true)

	r := newReport(routes.Map{"scoring": {}}, newTracker(), oldVisits, pins, newRescuer(nil), newApp, oldApp)
	f := r.Features[0]
	if f.Visits != minVisits || !strings.Contains(f.Trouble, "on old") {
		t.Errorf("got %d visits and trouble %q, want %d and a warning about old", f.Visits, f.Trouble, minVisits)
	}
}
