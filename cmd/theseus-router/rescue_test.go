package main

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// compare sends enough visits to both versions, one after the other.
func compare(rs *rescuer, feature string, onNew, onOld int) {
	for range tryVisits {
		rs.result(feature, false, onNew)
		rs.result(feature, true, onOld)
	}
}

func TestRescueSwitchesWhenOldWorks(t *testing.T) {
	hubDown := true
	saved := ""
	rs := newRescuer(func(feature, reason string) error {
		if hubDown {
			return errors.New("hub is down")
		}
		saved = feature + ", " + reason
		return nil
	})

	rs.start("reports", "9 of 20 visits failed")
	old := 0
	for range 10 {
		if rs.wantsOld("reports", "GET") {
			old++
		}
		if rs.wantsOld("reports", "POST") {
			t.Fatal("a save must not be used as a test")
		}
	}
	if old != 5 {
		t.Errorf("%d of 10 page views went to old, want half", old)
	}
	if rs.wantsOld("campaigns", "GET") || rs.wantsOld("campaigns", "GET") {
		t.Error("other features should stay on new")
	}

	compare(rs, "reports", 500, 200)
	rs.tick(time.Now())
	if !rs.wantsOld("reports", "POST") || !rs.wantsOld("reports", "GET") || !rs.wantsOld("reports", "GET") {
		t.Error("should hold on old while the hub is down")
	}

	hubDown = false
	rs.tick(time.Now())
	if want := "reports, auto: 9 of 20 visits failed"; saved != want {
		t.Errorf("saved %q, want %q", saved, want)
	}
	if rs.switching("reports") {
		t.Error("the hub's pin should be in charge now")
	}
}

func TestRescueOnlyMovesWhenOldIsBetter(t *testing.T) {
	for _, tt := range []struct {
		name         string
		onNew, onOld int
		stuck        string
	}{
		{"both fail, like when the database is down", 500, 500, "fails on old too"},
		{"old never had this page", 500, 404, "doesn't have this page"},
		{"it got better by itself", 200, 200, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rs := newRescuer(func(feature, reason string) error {
				t.Error("should not have switched")
				return nil
			})
			rs.start("reports", "20 of 20 visits failed")
			compare(rs, "reports", tt.onNew, tt.onOld)
			rs.tick(time.Now())
			if got := rs.stuck("reports"); (tt.stuck == "") != (got == "") || !strings.Contains(got, tt.stuck) {
				t.Errorf("stuck = %q, want %q", got, tt.stuck)
			}
			if rs.switching("reports") {
				t.Error("the try should be over")
			}
		})
	}
}

// Two features break in one release. Each one is compared by itself.
func TestTwoBrokenFeaturesBothMove(t *testing.T) {
	moved := map[string]bool{}
	rs := newRescuer(func(feature, reason string) error {
		moved[feature] = true
		return nil
	})
	rs.start("games", "all failed")
	rs.start("scoring", "all failed")
	compare(rs, "games", 500, 200)
	compare(rs, "scoring", 500, 200)
	rs.tick(time.Now())
	if !moved["games"] || !moved["scoring"] {
		t.Errorf("moved = %v, want both", moved)
	}
}

func TestAFewWrongLinksDontStopARescue(t *testing.T) {
	rs := newRescuer(func(string, string) error { return nil })
	rs.start("games", "all failed")
	for i := range tryVisits {
		rs.result("games", false, 500)
		status := 200
		if i < 4 {
			status = 404
		}
		rs.result("games", true, status)
	}
	if rs.stuck("games") != "" || !rs.switching("games") {
		t.Error("4 wrong links of 10 is normal, so games should move")
	}
}

func TestTriesAndRestsEnd(t *testing.T) {
	rs := newRescuer(func(string, string) error { return nil })
	rs.start("reports", "broken")
	rs.result("reports", false, 500) // then nobody else comes
	rs.tick(time.Now())
	if !rs.switching("reports") {
		t.Error("the try just started")
	}
	rs.tick(time.Now().Add(tryTime + time.Second))
	if rs.switching("reports") {
		t.Error("too quiet to compare, so the try should end")
	}

	rs.start("reports", "broken")
	compare(rs, "reports", 500, 500)
	rs.start("reports", "still broken") // too soon, nothing happens
	rs.tick(time.Now())
	if rs.switching("reports") || rs.stuck("reports") == "" {
		t.Error("should be resting")
	}
	rs.tick(time.Now().Add(restTime + time.Second))
	rs.start("reports", "still broken")
	if !rs.switching("reports") {
		t.Error("should try again after resting")
	}
}
