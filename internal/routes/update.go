package routes

import (
	"fmt"
	"path"
	"slices"

	"github.com/Yengner/theseus/internal/fingerprint"
)

// Split moves one address, and everything in its folder, into its own feature.
func Split(cfg *fingerprint.Config, files map[string]string, name, address string) error {
	if _, ok := cfg.Features[name]; ok {
		return fmt.Errorf("there's already a feature called %s", name)
	}
	f := fingerprint.Feature{}
	for _, r := range Find(files) {
		if r.Address != address {
			continue
		}
		if owners := cfg.Owners(r.File); len(owners) == 1 {
			f.Shared = cfg.Features[owners[0]].Shared // splitting must not remove a safety rule
		}
		f.Entry = append(f.Entry, path.Dir(r.File)+"/")
	}
	if len(f.Entry) == 0 {
		return fmt.Errorf("there's no address %s. To list them: theseus routes", address)
	}
	cfg.Features[name] = f
	return nil
}

// Update adds new addresses and drops entries whose files are gone. It never
// moves anything you already placed. It returns what it changed.
func Update(cfg *fingerprint.Config, src fingerprint.Source, tsconfig string) ([]string, error) {
	var changes []string
	for name, f := range cfg.Features {
		var alive []string
		for _, entry := range f.Entry {
			if matchesAny(entry, src.Blobs()) {
				alive = append(alive, entry)
			} else {
				changes = append(changes, fmt.Sprintf("- %s: %s is gone", name, entry))
			}
		}
		f.Entry = alive
		cfg.Features[name] = f
		if len(alive) == 0 {
			delete(cfg.Features, name)
			changes = append(changes, fmt.Sprintf("- %s has nothing left, removed", name))
		}
	}

	draft, err := Draft(cfg.App, src, tsconfig)
	if err != nil {
		return nil, err
	}
	for _, r := range Find(src.Blobs()) {
		if len(cfg.Owners(r.File)) > 0 {
			continue
		}
		name := draft.Owners(r.File)[0]
		f, known := cfg.Features[name]
		if !known {
			f.Shared = draft.Features[name].Shared
		}
		// Take the draft's folder, unless it would swallow someone else's pages.
		entry := r.File
		for _, e := range draft.Features[name].Entry {
			if fingerprint.Covers(e, r.File) && !ownedByOthers(cfg, src.Blobs(), e, name) {
				entry = e
			}
		}
		f.Entry = append(f.Entry, entry)
		cfg.Features[name] = f
		changes = append(changes, fmt.Sprintf("+ %s: %s", name, entry))
	}
	slices.Sort(changes)
	return changes, nil
}

// ownedByOthers reports whether an entry covers a page that another feature has.
func ownedByOthers(cfg *fingerprint.Config, files map[string]string, entry, name string) bool {
	return slices.ContainsFunc(Find(files), func(r Route) bool {
		owners := cfg.Owners(r.File)
		return fingerprint.Covers(entry, r.File) && len(owners) > 0 && !slices.Contains(owners, name)
	})
}
