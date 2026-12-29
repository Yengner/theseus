package routes

import (
	"slices"
	"strings"

	"github.com/Yengner/theseus/internal/fingerprint"
)

// Map is every feature. It's all the router needs to know about the app.
type Map map[string]Group

// Group is one feature's addresses.
type Group struct {
	Shared bool     `json:"shared,omitempty"` // only a person can switch it
	Paths  []string `json:"paths"`
}

// NewMap builds the map from theseus.yaml and the app's files.
func NewMap(cfg *fingerprint.Config, files map[string]string) Map {
	m := Map{}
	for _, r := range Find(files) {
		for _, name := range Owners(cfg, r.File) {
			g := m[name]
			g.Shared = cfg.Features[name].Shared
			g.Paths = append(g.Paths, r.Address)
			m[name] = g
		}
	}
	return m
}

// Table answers "which feature is this path?" quickly.
type Table struct {
	rows []row // most exact first
}

type row struct {
	parts   []string
	feature string
}

func NewTable(m Map) *Table {
	t := &Table{}
	for name, g := range m {
		for _, a := range g.Paths {
			t.rows = append(t.rows, row{split(a), name})
		}
	}
	// /reports/archive has to be tried before /reports/[id].
	slices.SortFunc(t.rows, func(a, b row) int {
		return slices.CompareFunc(a.parts, b.parts, func(x, y string) int {
			if d := looseness(x) - looseness(y); d != 0 {
				return d
			}
			return strings.Compare(x, y)
		})
	})
	return t
}

// Feature returns the feature a path belongs to, or "other".
func (t *Table) Feature(path string) string {
	parts := split(path)
	for _, r := range t.rows {
		if match(r.parts, parts) {
			return r.feature
		}
	}
	return "other"
}

// looseness is 0 for an exact word, 1 for [id], and 2 for [...rest].
func looseness(part string) int {
	switch {
	case strings.HasPrefix(part, "[..."), strings.HasPrefix(part, "[[..."):
		return 2
	case strings.HasPrefix(part, "["):
		return 1
	}
	return 0
}

func match(pattern, parts []string) bool {
	for i, p := range pattern {
		if looseness(p) == 2 {
			return len(parts) > i || strings.HasPrefix(p, "[[") // [[...x]] also matches nothing
		}
		if i >= len(parts) || looseness(p) == 0 && p != parts[i] {
			return false
		}
	}
	return len(pattern) == len(parts)
}

// split turns "/reports/details" into its words. "/" has none.
func split(path string) []string {
	return strings.FieldsFunc(path, func(r rune) bool { return r == '/' })
}
