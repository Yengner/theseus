package main

import (
	"context"
	"encoding/json"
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
		fmt.Fprintf(tw, "%s\t%v\n", r.Address, p.cfg.Owners(r.File))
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

// writeMap saves what the router needs to know, but only if theseus.yaml is right.
func writeMap(ctx context.Context, out io.Writer) error {
	if err := checkConfig(ctx, out); err != nil {
		return err
	}
	p, err := openProject(ctx)
	if err != nil {
		return err
	}
	snap, err := gitrepo.Open(ctx, p.root, "HEAD")
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(routes.NewMap(p.cfg, snap.Blobs()), "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(p.root, "theseus.map.json"), append(data, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Fprintln(out, "wrote theseus.map.json")
	return nil
}

// setShared changes whether only a person may switch a feature.
func setShared(ctx context.Context, out io.Writer, name string, shared bool) error {
	p, err := openProject(ctx)
	if err != nil {
		return err
	}
	f, ok := p.cfg.Features[name]
	if !ok {
		return fmt.Errorf("there's no feature called %s", name)
	}
	f.Shared = shared
	p.cfg.Features[name] = f
	file := filepath.Join(p.root, "theseus.yaml")
	if err := os.WriteFile(file, []byte(routes.Write(p.cfg)), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(out, "%s shared: %v\n", name, shared)
	return nil
}

func saveConfig(p *project) error {
	file := filepath.Join(p.root, "theseus.yaml")
	return os.WriteFile(file, []byte(routes.Write(p.cfg)), 0o644)
}

// splitFeature gives one address its own feature.
func splitFeature(ctx context.Context, out io.Writer, name, address string) error {
	p, err := openProject(ctx)
	if err != nil {
		return err
	}
	snap, err := gitrepo.Open(ctx, p.root, "HEAD")
	if err != nil {
		return err
	}
	if err := routes.Split(p.cfg, snap.Blobs(), name, address); err != nil {
		return err
	}
	if err := saveConfig(p); err != nil {
		return err
	}
	fmt.Fprintf(out, "%s is now its own feature\n", name)
	return nil
}

// updateConfig brings theseus.yaml up to date with the last commit.
func updateConfig(ctx context.Context, out io.Writer) error {
	p, err := openProject(ctx)
	if err != nil {
		return err
	}
	snap, err := gitrepo.Open(ctx, p.root, "HEAD")
	if err != nil {
		return err
	}
	tsconfig, _ := os.ReadFile(filepath.Join(p.root, "tsconfig.json")) // fine if it's missing
	changes, err := routes.Update(p.cfg, snap, string(tsconfig))
	if err != nil {
		return err
	}
	for _, change := range changes {
		fmt.Fprintln(out, change)
	}
	if len(changes) == 0 {
		fmt.Fprintln(out, "theseus.yaml already matches the last commit")
		return nil
	}
	return saveConfig(p)
}
