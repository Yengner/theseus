package main

import (
	"context"
	"fmt"
	"io"

	"github.com/Yengner/theseus/internal/fingerprint"
	"github.com/Yengner/theseus/internal/gitrepo"
	"github.com/Yengner/theseus/internal/lane"
	"github.com/Yengner/theseus/internal/routes"
)

// printLane compares the last commit with base. The first line is only the lane,
// so GitHub Actions can read it. The rest is for people.
func printLane(ctx context.Context, out io.Writer, base string) error {
	root, err := gitrepo.Root(ctx, ".")
	if err != nil {
		return err
	}
	files, err := gitrepo.Changed(ctx, root, base, "HEAD")
	if err != nil {
		return err
	}
	messages, err := gitrepo.Messages(ctx, root, base, "HEAD")
	if err != nil {
		return err
	}
	before, err := versionAt(ctx, root, base)
	if err != nil {
		return err
	}
	after, err := versionAt(ctx, root, "HEAD")
	if err != nil {
		return err
	}
	picked, reasons := lane.Pick(files, lane.Asked(messages), before, after)
	fmt.Fprintln(out, picked)
	for _, r := range reasons {
		fmt.Fprintln(out, r)
	}
	return nil
}

// versionAt reads the app, and its theseus.yaml, as they were in ref.
func versionAt(ctx context.Context, root, ref string) (lane.Version, error) {
	v := lane.Version{Users: map[string][]string{}, Pages: map[string]string{}}
	snap, err := gitrepo.Open(ctx, root, ref)
	if err != nil {
		return v, err
	}
	data, err := snap.Read("theseus.yaml")
	if err != nil {
		return v, fmt.Errorf("%s: %w", ref, err)
	}
	if v.Config, err = fingerprint.ParseConfig("theseus.yaml in "+ref, data); err != nil {
		return v, err
	}
	scanner := fingerprint.NewScanner(v.Config, snap)
	for name := range v.Config.Features {
		print, err := scanner.Feature(name)
		if err != nil {
			return v, err
		}
		for file := range print.Files {
			v.Users[file] = append(v.Users[file], name)
		}
	}
	for _, r := range routes.Find(snap.Blobs()) {
		v.Pages[r.File] = r.Address
	}
	return v, nil
}
