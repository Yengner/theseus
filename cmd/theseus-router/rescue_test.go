package main

import (
	"errors"
	"testing"
	"time"
)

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
	if !rs.wantsOld("reports", "GET") {
		t.Error("a page view should be tried on old")
	}
	if rs.wantsOld("reports", "POST") {
		t.Error("a save must not be used as a test")
	}
	if rs.wantsOld("campaigns", "GET") {
		t.Error("other features should stay on new")
	}

	for range tryVisits {
		rs.result("reports", 200)
	}
	rs.tick(time.Now())
	if !rs.wantsOld("reports", "POST") {
		t.Error("should hold on old while the hub is down")
	}

	hubDown = false
	rs.tick(time.Now())
	if want := "reports, auto: 9 of 20 visits failed"; saved != want {
		t.Errorf("saved %q, want %q", saved, want)
	}
	if rs.wantsOld("reports", "GET") {
		t.Error("the hub's pin should be in charge now")
	}
}

func TestRescueStopsWhenOldFailsToo(t *testing.T) {
	rs := newRescuer(func(feature, reason string) error {
		t.Error("should not have switched")
		return nil
	})
	rs.start("reports", "Meta is down")
	for range tryVisits {
		rs.result("reports", 500)
	}
	if !rs.stuck("reports") {
		t.Error("a person should be told that old fails too")
	}
	rs.start("reports", "still down") // too soon, nothing happens
	rs.tick(time.Now())
	if rs.wantsOld("reports", "GET") {
		t.Error("should stay on new")
	}

	rs.tick(time.Now().Add(restTime + time.Second))
	rs.start("reports", "still down")
	if !rs.wantsOld("reports", "GET") {
		t.Error("should try again after resting")
	}
}
