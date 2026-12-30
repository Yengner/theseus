// Package fingerprint gives each feature a short code that changes
// when the feature, or anything it imports, changes.
package fingerprint

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

// Source is a set of files, such as one Git commit. Tests use a fake.
type Source interface {
	Blobs() map[string]string // path -> hash of the contents
	Read(path string) ([]byte, error)
}

// Print is a feature's fingerprint and the files behind it.
type Print struct {
	Hash  string
	Files map[string]string // path -> hash of the contents
}

// Scanner finds the files each feature depends on.
type Scanner struct {
	cfg     *Config
	src     Source
	imports map[string][]string // remembers files already read
}

func NewScanner(cfg *Config, src Source) *Scanner {
	return &Scanner{cfg: cfg, src: src, imports: make(map[string][]string)}
}

// Feature fingerprints one feature. Hash is "" if none of its entry files exist.
func (s *Scanner) Feature(name string) (Print, error) {
	blobs := s.src.Blobs()
	p := Print{Files: make(map[string]string)}

	// Start at the entry files and follow imports until nothing new turns up.
	queue := s.entryFiles(name)
	for len(queue) > 0 {
		file := queue[0]
		queue = queue[1:]
		if _, seen := p.Files[file]; seen {
			continue // also stops us going around in circles
		}
		p.Files[file] = blobs[file]

		next, err := s.importsOf(file)
		if err != nil {
			return Print{}, fmt.Errorf("feature %s: %w", name, err)
		}
		queue = append(queue, next...)
	}
	if len(p.Files) == 0 {
		return p, nil
	}

	// Go visits maps in random order, so sort first. Otherwise the same
	// files could give a different fingerprint every time.
	paths := make([]string, 0, len(p.Files))
	for file := range p.Files {
		paths = append(paths, file)
	}
	slices.Sort(paths)
	h := sha256.New()
	for _, file := range paths {
		fmt.Fprintf(h, "%s %s\n", p.Files[file], file)
	}
	p.Hash = hex.EncodeToString(h.Sum(nil))
	return p, nil
}

func (s *Scanner) entryFiles(name string) []string {
	var files []string
	for _, entry := range s.cfg.Features[name].Entry {
		if !strings.HasSuffix(entry, "/") {
			if _, ok := s.src.Blobs()[entry]; ok {
				files = append(files, entry)
			}
			continue
		}
		for file := range s.src.Blobs() {
			if strings.HasPrefix(file, entry) && isCode(file) && !strings.Contains(file, ".test.") &&
				slices.Contains(s.cfg.Owners(file), name) { // not a smaller feature inside this one
				files = append(files, file)
			}
		}
	}
	return files
}

// importRE finds the path in: from '...', import '...', import('...'), require('...').
var importRE = regexp.MustCompile(`(?:\bfrom|\bimport|\brequire)\s*\(?\s*['"]([^'"\n]+)['"]`)

// importsOf returns the project files that file imports. npm packages are skipped.
func (s *Scanner) importsOf(file string) ([]string, error) {
	if !isCode(file) {
		return nil, nil
	}
	if found, ok := s.imports[file]; ok {
		return found, nil
	}
	code, err := s.src.Read(file)
	if err != nil {
		return nil, err
	}
	var found []string
	for _, m := range importRE.FindAllSubmatch(code, -1) {
		if target := s.resolve(file, string(m[1])); target != "" {
			found = append(found, target)
		}
	}
	s.imports[file] = found
	return found, nil
}

// resolve turns an import like "@/lib/dates" into a real file, or "" if there is none.
func (s *Scanner) resolve(from, spec string) string {
	base := ""
	if strings.HasPrefix(spec, ".") {
		base = path.Join(path.Dir(from), spec)
	}
	for prefix, folder := range s.cfg.Aliases {
		if strings.HasPrefix(spec, prefix) {
			base = path.Join(folder, strings.TrimPrefix(spec, prefix))
		}
	}
	if base == "" {
		return "" // an npm package
	}
	for _, ending := range []string{"", ".ts", ".tsx", ".js", ".jsx", "/index.ts", "/index.tsx", "/index.js"} {
		if _, ok := s.src.Blobs()[base+ending]; ok {
			return base + ending
		}
	}
	return ""
}

func isCode(file string) bool {
	switch path.Ext(file) {
	case ".ts", ".tsx", ".js", ".jsx", ".mjs":
		return true
	}
	return false
}

// Diff lists the files added, removed, or edited between two prints.
func Diff(before, after Print) []string {
	var changed []string
	for file, blob := range after.Files {
		if before.Files[file] != blob {
			changed = append(changed, file)
		}
	}
	for file := range before.Files {
		if _, still := after.Files[file]; !still {
			changed = append(changed, file)
		}
	}
	slices.Sort(changed)
	return changed
}
