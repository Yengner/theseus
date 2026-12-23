package main

import (
	"context"
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"slices"
	"text/tabwriter"

	"github.com/Yengner/mini-apollo/internal/fingerprint"
	"github.com/Yengner/mini-apollo/internal/gitrepo"
)

// project is the repo in the current folder and its mini.yaml.
type project struct {
	root string
	cfg  *fingerprint.Config
}

func openProject(ctx context.Context) (*project, error) {
	root, err := gitrepo.Root(ctx, ".")
	if err != nil {
		return nil, err
	}
	cfg, err := fingerprint.LoadConfig(filepath.Join(root, "mini.yaml"))
	if err != nil {
		return nil, err
	}
	return &project{root: root, cfg: cfg}, nil
}

// prints fingerprints every feature as it was in ref.
func (p *project) prints(ctx context.Context, ref string) (map[string]fingerprint.Print, error) {
	snap, err := gitrepo.Open(ctx, p.root, ref)
	if err != nil {
		return nil, err
	}
	scanner := fingerprint.NewScanner(p.cfg, snap)
	out := make(map[string]fingerprint.Print)
	for name := range p.cfg.Features {
		if out[name], err = scanner.Feature(name); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (p *project) names() []string {
	return slices.Sorted(maps.Keys(p.cfg.Features))
}

func printFingerprints(ctx context.Context, out io.Writer, ref string) error {
	// 
	p, err := openProject(ctx)
	if err != nil {
		return err
	}
	prints, err := p.prints(ctx, ref)
	if err != nil {
		return err
	}
	tw := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "FEATURE\tFINGERPRINT\tFILES")
	for _, name := range p.names() {
		fmt.Fprintf(tw, "%s\t%s\t%d\n", name, short(prints[name].Hash), len(prints[name].Files))
	}
	return tw.Flush()
}

func printChanged(ctx context.Context, out io.Writer, oldRef, newRef string) error {
	p, err := openProject(ctx)
	if err != nil {
		return err
	}
	before, err := p.prints(ctx, oldRef)
	if err != nil {
		return err
	}
	after, err := p.prints(ctx, newRef)
	if err != nil {
		return err
	}

	const maxFiles = 5
	for _, name := range p.names() {
		b, a := before[name], after[name]
		if b.Hash == a.Hash {
			fmt.Fprintf(out, "%s: same\n", name)
			continue
		}
		fmt.Fprintf(out, "%s: %s -> %s\n", name, short(b.Hash), short(a.Hash))
		files := fingerprint.Diff(b, a)
		for _, file := range files[:min(len(files), maxFiles)] {
			fmt.Fprintf(out, "    %s\n", file)
		}
		if extra := len(files) - maxFiles; extra > 0 {
			fmt.Fprintf(out, "    and %d more\n", extra)
		}
	}
	return nil
}

func short(hash string) string {
	if hash == "" {
		return "missing"
	}
	return hash[:12]
}
