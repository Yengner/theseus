package routes

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/Yengner/theseus/internal/fingerprint"
)

// Examples lists the real addresses to visit for each feature. An address like
// /games/[id] needs an example in theseus.yaml, and missing lists the ones without.
func Examples(cfg *fingerprint.Config, files map[string]string) (visit map[string][]string, missing []string) {
	visit = map[string][]string{}
	for name, f := range cfg.Features {
		visit[name] = slices.Clone(f.Try)
	}
	pages := Map{}
	for _, r := range Find(files) {
		pages[r.Address] = Group{Paths: []string{r.Address}}
	}
	answers := NewTable(pages) // says which page really answers an address

	for _, r := range Find(files) {
		if !strings.HasPrefix(path.Base(r.File), "page.") {
			continue // an API may change something, so only visit pages
		}
		for _, name := range cfg.Owners(r.File) {
			covered := slices.ContainsFunc(visit[name], func(a string) bool { return answers.Feature(a) == r.Address })
			switch {
			case covered:
			case strings.Contains(r.Address, "["):
				missing = append(missing, fmt.Sprintf("%s in %s", r.Address, name))
			default:
				visit[name] = append(visit[name], r.Address)
			}
		}
	}
	return visit, missing
}
