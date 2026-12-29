// Package routes finds the web addresses in a Next.js app.
package routes

import (
	"cmp"
	"path"
	"slices"
	"strings"
)

// Route is one address and the file that answers it.
type Route struct {
	Address string // like /reports/details
	File    string // like src/app/(root)/reports/details/page.tsx
}

// Find returns every address in the app, sorted. Files is keyed by path.
func Find(files map[string]string) []Route {
	var found []Route
	for file := range files {
		if addr, ok := address(file); ok {
			found = append(found, Route{addr, file})
		}
	}
	slices.SortFunc(found, func(a, b Route) int {
		return cmp.Or(cmp.Compare(a.Address, b.Address), cmp.Compare(a.File, b.File))
	})
	return found
}

// address turns a file into its web address, using Next.js's folder rules.
func address(file string) (string, bool) {
	inApp, ok := strings.CutPrefix(strings.TrimPrefix(file, "src/"), "app/")
	if !ok {
		return "", false
	}
	name, ending, _ := strings.Cut(path.Base(file), ".")
	if name != "page" && name != "route" || !slices.Contains([]string{"tsx", "ts", "jsx", "js"}, ending) {
		return "", false
	}

	parts := []string{""} // so the result starts with "/"
	for _, folder := range strings.Split(path.Dir(inApp), "/") {
		switch {
		case folder == ".": // the home page
		case strings.HasPrefix(folder, "_"), strings.HasPrefix(folder, "(."):
			return "", false // private, or a popup version of another page
		case strings.HasPrefix(folder, "("), strings.HasPrefix(folder, "@"):
			// (root) and @modal only organize files. They aren't in the address.
		default:
			parts = append(parts, folder)
		}
	}
	if len(parts) == 1 {
		return "/", true
	}
	return strings.Join(parts, "/"), true
}
