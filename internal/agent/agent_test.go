package agent

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

// fakeRuntime pretends to be Docker. It records every call
// and can be told to fail on purpose.
type fakeRuntime struct {
	running  string           // image currently running, "" if none
	pullErr  error            // returned by Pull
	startErr map[string]error // returned by Start, per image
	calls    []string         // every call, in order
}

// Compile-time check: fails to build if fakeRuntime stops matching Runtime.
var _ Runtime = (*fakeRuntime)(nil)

func (f *fakeRuntime) Pull(ctx context.Context, image string) error {
	f.calls = append(f.calls, "pull "+image)
	return f.pullErr
}

func (f *fakeRuntime) Running(ctx context.Context, service string) (string, error) {
	f.calls = append(f.calls, "running")
	return f.running, nil
}

func (f *fakeRuntime) Stop(ctx context.Context, service string) error {
	f.calls = append(f.calls, "stop")
	f.running = ""
	return nil
}

func (f *fakeRuntime) Start(ctx context.Context, service, image string) error {
	f.calls = append(f.calls, "start "+image)
	if err := f.startErr[image]; err != nil {
		return err
	}
	f.running = image
	return nil
}

// fakeHealth always gives the same answer.
type fakeHealth struct{ healthy bool }

func (h fakeHealth) Healthy(ctx context.Context, service string) bool {
	return h.healthy
}

func TestApplyPlan(t *testing.T) {
	boom := errors.New("boom")

	tests := []struct {
		name      string
		running   string
		pullErr   error
		startErr  map[string]error
		healthy   bool
		from, to  string
		want      Status
		wantCalls []string
	}{
		{
			name:    "new version becomes healthy",
			running: "a", from: "a", to: "b", healthy: true,
			want:      Succeeded,
			wantCalls: []string{"pull b", "running", "stop", "start b"},
		},
		{
			name:    "pull fails, old container untouched",
			running: "a", from: "a", to: "b", pullErr: boom,
			want:      Failed,
			wantCalls: []string{"pull b"},
		},
		{
			name:    "already running the new version",
			running: "b", from: "a", to: "b",
			want:      Succeeded,
			wantCalls: []string{"pull b", "running"},
		},
		{
			name:    "new version never healthy, rolls back",
			running: "a", from: "a", to: "b", healthy: false,
			want:      RolledBack,
			wantCalls: []string{"pull b", "running", "stop", "start b", "stop", "start a"},
		},
		{
			name:    "new version fails to start, rolls back",
			running: "a", from: "a", to: "b",
			startErr:  map[string]error{"b": boom},
			want:      RolledBack,
			wantCalls: []string{"pull b", "running", "stop", "start b", "stop", "start a"},
		},
		{
			name:    "rollback also fails",
			running: "a", from: "a", to: "b", healthy: false,
			startErr:  map[string]error{"a": boom},
			want:      Failed,
			wantCalls: []string{"pull b", "running", "stop", "start b", "stop", "start a"},
		},
		{
			name:    "something else is running, plan refused",
			running: "c", from: "a", to: "b",
			want:      Failed,
			wantCalls: []string{"pull b", "running"},
		},
		{
			name:    "first deploy fails, nothing to roll back to",
			running: "", from: "", to: "b", healthy: false,
			want:      Failed,
			wantCalls: []string{"pull b", "running", "start b", "stop"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rt := &fakeRuntime{running: tt.running, pullErr: tt.pullErr, startErr: tt.startErr}
			hc := fakeHealth{healthy: tt.healthy}

			got := ApplyPlan(context.Background(), rt, hc, "api", tt.from, tt.to, 10*time.Millisecond)

			if got.Status != tt.want {
				t.Errorf("status = %v, want %v (reason: %s)", got.Status, tt.want, got.Reason)
			}
			if got.Reason == "" {
				t.Error("empty reason")
			}
			if !slices.Equal(rt.calls, tt.wantCalls) {
				t.Errorf("calls = %v\nwant    %v", rt.calls, tt.wantCalls)
			}
		})
	}
}
