package routes

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Yengner/theseus/internal/fingerprint"
)

// Owners returns the features that claim a file, sorted.
func Owners(cfg *fingerprint.Config, file string) []string {
	var names []string
	for name, f := range cfg.Features {
		if slices.ContainsFunc(f.Entry, func(e string) bool { return covers(e, file) }) {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

func covers(entry, file string) bool {
	return entry == file || strings.HasSuffix(entry, "/") && strings.HasPrefix(file, entry)
}

// Check compares the feature list with the real app and describes each problem.
func Check(cfg *fingerprint.Config, files map[string]string) []string {
	var problems []string
	for _, r := range Find(files) {
		switch owners := Owners(cfg, r.File); len(owners) {
		case 0:
			problems = append(problems, fmt.Sprintf("%s is in no feature (%s)", r.Address, r.File))
		case 1:
		default:
			problems = append(problems, fmt.Sprintf("%s is in %s", r.Address, strings.Join(owners, " and ")))
		}
	}

	var dead []string
	for name, f := range cfg.Features {
		for _, entry := range f.Entry {
			if !matchesAny(entry, files) {
				dead = append(dead, fmt.Sprintf("%s lists %s, which doesn't exist", name, entry))
			}
		}
	}
	slices.Sort(dead)
	return append(problems, dead...)
}

func matchesAny(entry string, files map[string]string) bool {
	for file := range files {
		if covers(entry, file) {
			return true
		}
	}
	return false
}
