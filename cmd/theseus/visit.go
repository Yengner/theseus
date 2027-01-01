package main

import (
	"context"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"

	"github.com/Yengner/theseus/internal/gitrepo"
	"github.com/Yengner/theseus/internal/precheck"
	"github.com/Yengner/theseus/internal/routes"
)

// visitFeatures opens every page on the copy at port, and fails if one is broken.
// The pages come from the folder you're in, so an old version is checked for its own pages.
func visitFeatures(ctx context.Context, out io.Writer, port string) error {
	number, err := strconv.Atoi(port)
	if err != nil {
		return fmt.Errorf("%q isn't a port, like 3001", port)
	}
	p, err := openProject(ctx)
	if err != nil {
		return err
	}
	snap, err := gitrepo.Open(ctx, p.root, "HEAD")
	if err != nil {
		return err
	}

	pages, missing := routes.Examples(p.cfg, snap.Blobs())
	problems := 0
	for _, name := range slices.Sorted(maps.Keys(pages)) {
		for _, address := range pages[name] {
			answer, note := precheck.Visit(ctx, number, address), ""
			switch {
			case !answer.OK():
				note = "  BROKEN"
				problems++
			case answer.NeedsLogin():
				note = "  only saw the login check"
			}
			fmt.Fprintf(out, "%-14s %s  %s%s\n", name, address, answer, note)
		}
	}
	for _, page := range missing { // not checked isn't the same as working
		fmt.Fprintf(out, "NOT CHECKED: %s needs an example under \"try\" in theseus.yaml\n", page)
		problems++
	}
	if problems > 0 {
		return fmt.Errorf("%d pages are broken or weren't checked", problems)
	}
	return nil
}
