package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/Yengner/theseus/internal/api"
	"github.com/Yengner/theseus/internal/canary"
)

// shares are the steps before everyone gets the new copy, in percent of visitors.
var shares = []int{5, 25, 50}

const (
	minStep = 10 * time.Second // even with lots of visits, give slow problems time to show
	maxStep = time.Minute      // with few visits, waiting longer proves nothing
)

// tryCanary gives the new copy more and more visitors, and stops at the first sign of trouble.
func (s *shipping) tryCanary(ctx context.Context, out io.Writer, next api.Version) error {
	s.inCanary = true
	for _, share := range shares {
		if err := s.canaryStep(ctx, out, api.Canary{Version: next, Share: share}); err != nil {
			return s.drop(ctx, next.Port, err)
		}
	}
	return nil
}

// canaryStep holds one share until it's proven, or explains why not.
func (s *shipping) canaryStep(ctx context.Context, out io.Writer, c api.Canary) error {
	started := time.Now()
	for {
		// This also tells the hub we're still here. If we die, the canary ends by itself.
		if err := s.client.KeepCanary(ctx, s.app.service, c); err != nil {
			return err
		}
		state, err := freshState(ctx, s.client, s.app.service)
		if err != nil {
			return err
		}
		waited := time.Since(started)

		report := state.Router.Canary
		if report == nil || report.Canary != c {
			if waited > 20*time.Second {
				return errors.New("the router never started the canary. Restart theseus start to get the latest one")
			}
		} else {
			visits, errs := 0, 0
			for _, f := range report.Features {
				visits, errs = visits+f.Visits, errs+f.Errors
			}
			line := fmt.Sprintf("%2d%%  %d visits, %d failed", c.Share, visits, errs)

			verdict, why := canary.Judge(*report, state.Router.Features)
			switch {
			case verdict == canary.Broken:
				fmt.Fprintln(out, line)
				return fmt.Errorf("stopped at %d%% of visitors: %s", c.Share, why)
			case verdict == canary.Unsure && s.despite == "" && waited > maxStep:
				fmt.Fprintln(out, line)
				return fmt.Errorf("can't tell if this release works: %s. %s", why, despiteHint)
			case verdict == canary.Unsure && s.despite == "":
				// keep looking, it may come back
			case waited < minStep:
			case verdict == canary.Wait && waited < maxStep:
			default:
				if verdict == canary.Wait {
					line += ", too few to prove much"
				}
				fmt.Fprintln(out, line)
				return nil
			}
		}

		select {
		case <-ctx.Done():
			return errors.New("you stopped it")
		case <-time.After(time.Second):
		}
	}
}

// drop gives up on the new copy. If some visitors were on it, they're moved off first.
func (s *shipping) drop(ctx context.Context, port int, why error) error {
	if !s.inCanary {
		return cleanUp(ctx, s.app.service, port, why)
	}
	ctx = context.WithoutCancel(ctx) // still works after Ctrl+C
	if err := s.endCanary(ctx); err != nil {
		return fmt.Errorf("%w\nnot shipped. Couldn't confirm that visitors left the canary, so it's still on port %d: %w", why, port, err)
	}
	return fmt.Errorf("not shipped, and everyone is back on the version from before: %w", removeCopy(ctx, s.app.service, port, why))
}

// endCanary waits until the router says nobody is on the canary.
func (s *shipping) endCanary(ctx context.Context) error {
	if err := s.client.EndCanary(ctx, s.app.service); err != nil {
		return err
	}
	return waitFor(ctx, 20*time.Second, "the router didn't confirm it", func(ctx context.Context) bool {
		state, err := s.client.AppState(ctx, s.app.service)
		return err == nil && state.SecondsAgo <= 10 && state.Router.Canary == nil
	})
}

const despiteHint = `If you have to ship anyway: theseus ship --despite "why"`

// takeReason removes a flag like --despite "why" from a ship command, and returns the why.
func takeReason(args []string, flag string) (rest []string, reason string, err error) {
	i := slices.Index(args, flag)
	if i < 0 {
		return args, "", nil
	}
	if args[0] != "ship" || i+1 == len(args) || strings.TrimSpace(args[i+1]) == "" || strings.HasPrefix(args[i+1], "--") {
		return nil, "", fmt.Errorf(`use it like this: theseus ship %s "why"`, flag)
	}
	return slices.Concat(args[:i], args[i+2:]), args[i+1], nil
}
