package hub

import (
	"errors"
	"testing"

	"github.com/Yengner/theseus/internal/api"
)

func TestCanaryEndsWhenShipGoesQuiet(t *testing.T) {
	h := newHub(t)
	mine := api.Canary{Version: api.Version{Commit: "c", Port: 3003}, Share: 5}
	other := api.Canary{Version: api.Version{Commit: "d", Port: 3004}, Share: 5}
	keep := func(c api.Canary) error { t.Helper(); return h.KeepCanary("gametime", c) }
	now := func() api.Canary {
		t.Helper()
		c, err := h.Canary("gametime")
		if err != nil {
			t.Fatal(err)
		}
		return c
	}

	if err := keep(mine); err != nil {
		t.Fatal(err)
	}
	mine.Share = 25
	if err := keep(mine); err != nil || now() != mine {
		t.Errorf("a bigger share: %v, %+v", err, now())
	}
	if err := keep(other); !errors.Is(err, errOtherCanary) {
		t.Errorf("a second release got in: %v", err)
	}

	// ship dies, so nobody renews it
	if _, err := h.db.Exec(`UPDATE canaries SET renewed_at = renewed_at - 60`); err != nil {
		t.Fatal(err)
	}
	if now() != (api.Canary{}) {
		t.Error("the canary outlived ship")
	}
	if err := keep(other); err != nil {
		t.Errorf("a dead release still blocks the next one: %v", err)
	}
	if err := h.EndCanary("gametime"); err != nil || now() != (api.Canary{}) {
		t.Errorf("end: %v, %+v", err, now())
	}
}
