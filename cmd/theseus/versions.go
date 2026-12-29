package main

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/Yengner/theseus/internal/api"
)

func printVersions(ctx context.Context, out io.Writer, client *api.Client, service string) error {
	v, err := client.Versions(ctx, service)
	if err != nil {
		return err
	}
	if v == (api.Versions{}) {
		fmt.Fprintln(out, "not set yet, so the router uses 3001 for new and 3002 for old")
		return nil
	}
	fmt.Fprintf(out, "new  %s on port %d\nold  %s on port %d\n", v.New.Commit, v.New.Port, v.Old.Commit, v.Old.Port)
	return nil
}

// useVersions points the router at two copies that are already running.
func useVersions(ctx context.Context, out io.Writer, client *api.Client, service, newCopy, oldCopy string) error {
	newVersion, err := parseVersion(newCopy)
	if err != nil {
		return err
	}

	oldVersion, err := parseVersion(oldCopy)
	if err != nil {
		return err
	}

	v := api.Versions{New: newVersion, Old: oldVersion}
	if err := client.SetVersions(ctx, service, v); err != nil {
		return err
	}
	return printVersions(ctx, out, client, service)
}

// parseVersion reads "8a1baf1d02c3@3003".
func parseVersion(s string) (api.Version, error) {
	commit, port, _ := strings.Cut(s, "@")
	n, err := strconv.Atoi(port)
	if err != nil || commit == "" {
		return api.Version{}, fmt.Errorf("%q should look like 8a1baf1d02c3@3003", s)
	}
	return api.Version{Commit: commit, Port: n}, nil
}
