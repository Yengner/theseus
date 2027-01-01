// Package lane decides how much testing a change needs.
package lane

import (
	"fmt"
	"maps"
	"path"
	"reflect"
	"slices"
	"strings"

	"github.com/Yengner/theseus/internal/fingerprint"
)

// Lane is how careful to be. A higher one is stricter.
type Lane int

const (
	NoShip   Lane = iota // nothing that runs changed
	Quick                // one feature
	Standard             // several features, a new page, or something we can't place
	Careful              // login, the database, the rules themselves
)

func (l Lane) String() string {
	return [...]string{"no-ship", "quick", "standard", "careful"}[l]
}

// Reason is one changed file, and the lane it asks for.
type Reason struct {
	Lane Lane
	File string
	Why  string
}

// Version is the app before or after the change.
type Version struct {
	Config *fingerprint.Config
	Users  map[string][]string // file -> the features that use it
	Pages  map[string]string   // file -> its address, like /games/[id]
}

// users lists the features that use a file, before or after the change.
func users(file string, before, after Version) []string {
	names := slices.Concat(before.Users[file], after.Users[file])
	slices.Sort(names)
	return slices.Compact(names)
}

// onlyAdds reports whether theseus.yaml only got new features, and none of them
// took a page from an old feature. Otherwise a new one could take the login page.
func onlyAdds(before, after Version) bool {
	for file := range before.Pages {
		if !slices.Equal(before.Config.Owners(file), after.Config.Owners(file)) {
			return false
		}
	}
	rest := *after.Config
	rest.Features = maps.Clone(rest.Features)
	maps.DeleteFunc(rest.Features, func(name string, _ fingerprint.Feature) bool {
		_, old := before.Config.Features[name]
		return !old
	})
	return len(after.Config.Features) > len(before.Config.Features) && reflect.DeepEqual(&rest, before.Config)
}

// listed reports whether a file matches one of the entries: "docs/", "*.md" or "a/file.sql".
func listed(entries []string, file string) bool {
	return slices.ContainsFunc(entries, func(entry string) bool {
		if strings.HasPrefix(entry, "*") {
			ok, _ := path.Match(entry, path.Base(file))
			return ok
		}
		return fingerprint.Covers(entry, file)
	})
}

// String is how a reason looks in the terminal and on GitHub.
func (r Reason) String() string {
	return strings.TrimRight(fmt.Sprintf("%-9s %s  %s", r.Lane, r.Why, r.File), " ")
}
