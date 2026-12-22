package agent

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

// fakeHub hands out one plan and can lose messages on purpose.
type fakeHub struct {
	plan         *Assignment
	heartbeatErr error
	loseReports  int      // how many reports fail before one gets through
	reports      []Status // reports that arrived
}

var _ Hub = (*fakeHub)(nil)

func (f *fakeHub) Heartbeat(ctx context.Context, service, image string, healthy bool) (*Assignment, error) {
	return f.plan, f.heartbeatErr
}

func (f *fakeHub) Report(ctx context.Context, service, planID string, res Result) error {
	if f.loseReports > 0 {
		f.loseReports--
		return errors.New("connection refused")
	}
	f.reports = append(f.reports, res.Status)
	return nil
}

type alwaysHealthy struct{}

func (alwaysHealthy) Healthy(ctx context.Context, service string) bool { return true }

func newLoop(h Hub, rt Runtime) *Loop {
	return &Loop{Hub: h, Runtime: rt, Health: alwaysHealthy{}, Service: "web", Timeout: time.Second}
}

func TestLostReportIsResentWithoutRollingBack(t *testing.T) {
	rt := &fakeRuntime{running: "a"}
	h := &fakeHub{plan: &Assignment{ID: "p1", From: "a", To: "b"}, loseReports: 1}

	if err := newLoop(h, rt).step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if rt.running != "b" {
		t.Errorf("running = %q, want b", rt.running)
	}
	if want := []Status{Succeeded}; !slices.Equal(h.reports, want) {
		t.Errorf("reports = %v, want %v", h.reports, want)
	}
}

func TestHubDownLeavesServiceAlone(t *testing.T) {
	rt := &fakeRuntime{running: "a"}
	h := &fakeHub{heartbeatErr: errors.New("connection refused")}

	if err := newLoop(h, rt).step(context.Background()); err == nil {
		t.Error("want an error when the hub is down")
	}
	if want := []string{"running"}; !slices.Equal(rt.calls, want) {
		t.Errorf("calls = %v, want %v", rt.calls, want)
	}
}
