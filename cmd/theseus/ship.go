package main

import (
	"context"
	"fmt"
	"io"

	"github.com/Yengner/theseus/internal/api"
	"github.com/Yengner/theseus/internal/ship"
)

// printReady shows what ship would do with today's versions. It changes nothing.
func printReady(ctx context.Context, out io.Writer, client *api.Client, service string) error {
	state, err := client.AppState(ctx, service)
	if err != nil {
		return err
	}
	d := ship.Decide(state)
	if len(d.Problems) == 0 {
		fmt.Fprintln(out, "new looks healthy, so it would become old")
	} else {
		fmt.Fprintln(out, "old would stay, because:")
		for _, p := range d.Problems {
			fmt.Fprintln(out, "  -", p)
		}
	}
	if d.Warning != "" {
		fmt.Fprintln(out, "warning:", d.Warning)
	}
	return nil
}
