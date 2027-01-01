// Package gitrepo reads files from a Git commit without checking it out.
package gitrepo

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// Root returns the top folder of the Git repo that contains dir.
func Root(ctx context.Context, dir string) (string, error) {
	out, err := git(ctx, dir, "rev-parse", "--show-toplevel")
	return strings.TrimSpace(string(out)), err
}

// Snapshot is every file in one commit.
type Snapshot struct {
	ctx   context.Context
	dir   string
	blobs map[string]string // path -> Git's hash of the contents
}

// Open lists the files in ref, which can be a commit, branch, or tag.
func Open(ctx context.Context, dir, ref string) (*Snapshot, error) {
	if strings.HasPrefix(ref, "-") {
		return nil, fmt.Errorf("invalid ref %q", ref) // git would read it as an option
	}
	out, err := git(ctx, dir, "ls-tree", "-r", "-z", "--full-tree", ref)
	if err != nil {
		return nil, err
	}
	s := &Snapshot{ctx: ctx, dir: dir, blobs: make(map[string]string)}
	for _, line := range strings.Split(string(out), "\x00") {
		// Each line looks like: 100644 blob 83baae61804e...<tab>src/app/page.tsx
		info, path, ok := strings.Cut(line, "\t")
		fields := strings.Fields(info)
		if ok && len(fields) == 3 && fields[1] == "blob" {
			s.blobs[path] = fields[2]
		}
	}
	return s, nil
}

// Blobs returns every path and Git's hash of its contents.
func (s *Snapshot) Blobs() map[string]string {
	return s.blobs
}

// Read returns a file's contents as they were in the commit.
func (s *Snapshot) Read(path string) ([]byte, error) {
	blob, ok := s.blobs[path]
	if !ok {
		return nil, fmt.Errorf("%s is not in this commit", path)
	}
	return git(s.ctx, s.dir, "cat-file", "blob", blob)
}

func git(ctx context.Context, dir string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(errOut.String()))
	}
	return out.Bytes(), nil
}

// Commit returns the short id of ref, like "8a1baf1d02c3".
func Commit(ctx context.Context, dir, ref string) (string, error) {
	out, err := git(ctx, dir, "rev-parse", "--verify", "--short=12", ref+"^{commit}")
	return strings.TrimSpace(string(out)), err
}

// FullCommit returns the whole id of ref, which is what GitHub wants.
func FullCommit(ctx context.Context, dir, ref string) (string, error) {
	out, err := git(ctx, dir, "rev-parse", "--verify", ref+"^{commit}")
	return strings.TrimSpace(string(out)), err
}

// Changed lists the files that ref changed since it left base. A renamed file is listed twice,
// with its old name and its new one.
func Changed(ctx context.Context, dir, base, ref string) ([]string, error) {
	if strings.HasPrefix(base, "-") {
		return nil, fmt.Errorf("invalid ref %q", base)
	}
	out, err := git(ctx, dir, "diff", "--name-only", "--no-renames", "-z", base+"..."+ref, "--")
	if err != nil {
		return nil, err
	}
	return strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 }), nil
}

// Messages returns the commit messages that ref has and base doesn't.
func Messages(ctx context.Context, dir, base, ref string) (string, error) {
	if strings.HasPrefix(base, "-") {
		return "", fmt.Errorf("invalid ref %q", base)
	}
	out, err := git(ctx, dir, "log", "--format=%B", base+".."+ref, "--")
	return string(out), err
}

// Uncommitted lists files that differ from the last commit.
func Uncommitted(ctx context.Context, dir string) ([]string, error) {
	out, err := git(ctx, dir, "status", "--porcelain")
	if err != nil {
		return nil, err
	}
	var files []string
	for _, line := range strings.Split(string(out), "\n") {
		if len(line) > 3 {
			files = append(files, line[3:]) // skip the " M " in front
		}
	}
	return files, nil
}

// Archive packs a commit's files into a tar. Uncommitted work isn't in it.
func Archive(ctx context.Context, dir, commit string) ([]byte, error) {
	return git(ctx, dir, "archive", "--format=tar", commit)
}

// Title returns the first line of a commit's message.
func Title(ctx context.Context, dir, ref string) (string, error) {
	out, err := git(ctx, dir, "log", "-1", "--format=%s", ref)
	return strings.TrimSpace(string(out)), err
}
