package routes

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Yengner/theseus/internal/fingerprint"
)

// Check compares the feature list with the real app and describes each problem.
func Check(cfg *fingerprint.Config, files map[string]string) []string {
	var problems []string
	for _, r := range Find(files) {
		switch owners := cfg.Owners(r.File); len(owners) {
		case 0:
			problems = append(problems, fmt.Sprintf("%s is in no feature (%s)", r.Address, r.File))
		case 1:
		default:
			problems = append(problems, fmt.Sprintf("%s is in %s", r.Address, strings.Join(owners, " and ")))
		}
	}

	table := NewTable(NewMap(cfg, files))
	var dead []string
	for name, f := range cfg.Features {
		for _, entry := range f.Entry {
			if !matchesAny(entry, files) {
				dead = append(dead, fmt.Sprintf("%s lists %s, which doesn't exist", name, entry))
			}
		}
		for _, address := range f.Try {
			if owner := table.Feature(address); owner != name {
				dead = append(dead, fmt.Sprintf("%s tries %s, which belongs to %s", name, address, owner))
			}
		}
	}
	slices.Sort(dead)
	return append(problems, dead...)
}

func matchesAny(entry string, files map[string]string) bool {
	for file := range files {
		if fingerprint.Covers(entry, file) {
			return true
		}
	}
	return false
}
