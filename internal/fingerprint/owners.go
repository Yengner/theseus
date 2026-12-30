package fingerprint

import (
	"slices"
	"strings"
)

// Owners returns the feature a file belongs to. The most exact entry wins, so
// "games/scoring/" beats "games/". Two names means the same entry is listed twice.
func (c *Config) Owners(file string) []string {
	var names []string
	best := 0
	for name, f := range c.Features {
		for _, entry := range f.Entry {
			if !Covers(entry, file) || len(entry) < best {
				continue
			}
			if len(entry) > best {
				best, names = len(entry), nil
			}
			if !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	slices.Sort(names)
	return names
}

// Covers reports whether an entry includes a file.
func Covers(entry, file string) bool {
	return entry == file || strings.HasSuffix(entry, "/") && strings.HasPrefix(file, entry)
}
