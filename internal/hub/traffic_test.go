package hub

import (
	"testing"
	"time"

	"github.com/Yengner/theseus/internal/api"
)

func TestTrafficKeepsEachMinuteOnce(t *testing.T) {
	h := newHub(t)
	now := time.Now().UTC().Truncate(time.Minute)
	send := func(at time.Time, visits int) {
		t.Helper()
		m := &api.Minute{At: at, New: api.Count{Visits: visits}}
		if err := h.SaveRouterReport("gametime", api.RouterReport{Minute: m}); err != nil {
			t.Fatal(err)
		}
	}
	send(now.Add(-25*time.Hour), 1)   // too old to keep
	send(now.Add(-90*time.Minute), 2) // kept, but not in the last hour
	send(now.Add(-time.Minute), 3)
	send(now.Add(-2*time.Minute), 4)
	send(now.Add(-2*time.Minute), 99)                                          // the same minute again
	if err := h.SaveRouterReport("gametime", api.RouterReport{}); err != nil { // an older router
		t.Fatal(err)
	}

	list, err := h.Traffic("gametime")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].New.Visits != 4 || list[1].New.Visits != 3 {
		t.Errorf("got %+v, want two minutes, oldest first", list)
	}
	var rows int
	if err := h.db.QueryRow(`SELECT count(*) FROM traffic`).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 3 {
		t.Errorf("%d minutes saved, want 3", rows)
	}
	if list, _ := h.Traffic("other"); len(list) != 0 {
		t.Errorf("another app got %+v", list)
	}
}
