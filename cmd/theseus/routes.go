package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"text/tabwriter"

	"github.com/Yengner/theseus/internal/gitrepo"
	"github.com/Yengner/theseus/internal/routes"
)

// initConfig writes a first theseus.yaml. It never replaces one you already have.
func initConfig(ctx context.Context, out io.Writer) error {
	root, err := gitrepo.Root(ctx, ".")
	if err != nil {
		return err
	}
	snap, err := gitrepo.Open(ctx, root, "HEAD")
	if err != nil {
		return err
	}
	if len(routes.Find(snap.Blobs())) == 0 {
		return errors.New("found no pages. Theseus only knows Next.js apps with an app/ folder")
	}
	tsconfig, _ := os.ReadFile(filepath.Join(root, "tsconfig.json")) // fine if it's missing

	cfg, err := routes.Draft(filepath.Base(root), snap, string(tsconfig))
	if err != nil {
		return err
	}

	file := filepath.Join(root, "theseus.yaml")
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.WriteString(routes.Write(cfg)); err != nil {
		return err
	}
	fmt.Fprintf(out, "wrote theseus.yaml with %d features\n", len(cfg.Features))
	return nil
}

// printRoutes lists every address and who owns it.
func printRoutes(ctx context.Context, out io.Writer) error {
	p, err := openProject(ctx)
	if err != nil {
		return err
	}
	snap, err := gitrepo.Open(ctx, p.root, "HEAD")
	if err != nil {
		return err
	}
	tw := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ADDRESS\tFEATURE")
	for _, r := range routes.Find(snap.Blobs()) {
		fmt.Fprintf(tw, "%s\t%v\n", r.Address, routes.Owners(p.cfg, r.File))
	}
	return tw.Flush()
}

// checkConfig fails if theseus.yaml doesn't match the app.
func checkConfig(ctx context.Context, out io.Writer) error {
	p, err := openProject(ctx)
	if err != nil {
		return err
	}
	snap, err := gitrepo.Open(ctx, p.root, "HEAD")
	if err != nil {
		return err
	}
	problems := routes.Check(p.cfg, snap.Blobs())
	for _, problem := range problems {
		fmt.Fprintln(out, problem)
	}
	if len(problems) > 0 {
		return fmt.Errorf("%d problems in theseus.yaml", len(problems))
	}
	fmt.Fprintf(out, "ok: every address is in exactly one of %d features\n", len(p.cfg.Features))
	return nil
}

// mergeFeatures joins features in theseus.yaml, or renames one.
func mergeFeatures(ctx context.Context, out io.Writer, into string, from []string) error {
	p, err := openProject(ctx)
	if err != nil {
		return err
	}
	if err := routes.Merge(p.cfg, into, from...); err != nil {
		return err
	}
	file := filepath.Join(p.root, "theseus.yaml")
	if err := os.WriteFile(file, []byte(routes.Write(p.cfg)), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(out, "%s now has %d entries\n", into, len(p.cfg.Features[into].Entry))
	return nil
}
