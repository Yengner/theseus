package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Yengner/theseus/internal/docker"
	"github.com/Yengner/theseus/internal/gitrepo"
)

// buildImage builds the last commit and returns the image's name.
func buildImage(ctx context.Context, out io.Writer) (string, error) {
	return buildCommit(ctx, out, "HEAD")
}

// buildCommit archives the exact revision selected before shipping.
func buildCommit(ctx context.Context, out io.Writer, ref string) (string, error) {
	p, err := openProject(ctx)
	if err != nil {
		return "", err
	}
	settings, err := readSettings(filepath.Join(p.root, p.cfg.Build.EnvFile), p.cfg.Build.Args)
	if err != nil {
		return "", err
	}
	commit, err := gitrepo.Commit(ctx, p.root, ref)
	if err != nil {
		return "", err
	}

	changed, err := gitrepo.Uncommitted(ctx, p.root)
	if err != nil {
		return "", err
	}
	if len(changed) > 0 {
		fmt.Fprintln(out, "left out, because they aren't committed:")
		for _, file := range changed {
			fmt.Fprintln(out, "  -", file)
		}
	}

	files, err := gitrepo.Archive(ctx, p.root, commit)
	if err != nil {
		return "", err
	}
	image := strings.ToLower(p.cfg.App) + ":" + commit // Docker doesn't allow capital letters
	fmt.Fprintln(out, "building", image)
	if err := docker.Build(ctx, image, commit, settings, files, os.Stderr); err != nil {
		return "", err
	}
	fmt.Fprintln(out, "built", image)
	return image, nil
}

// readSettings takes only the named values out of an env file.
func readSettings(file string, names []string) (map[string]string, error) {
	if len(names) == 0 {
		return nil, nil
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	all := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		name, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if ok && !strings.HasPrefix(name, "#") {
			all[strings.TrimSpace(name)] = strings.Trim(strings.TrimSpace(value), `"'`)
		}
	}

	settings := map[string]string{}
	for _, name := range names {
		if all[name] == "" {
			return nil, fmt.Errorf("%s has no value for %s", file, name)
		}
		settings[name] = all[name]
	}
	return settings, nil
}
