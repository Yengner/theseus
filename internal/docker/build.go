package docker

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"slices"
)

// Build makes an image from a tar of files. Docker's progress goes to log.
func Build(ctx context.Context, image, commit string, settings map[string]string, files []byte, log io.Writer) error {
	args := []string{"build", "-t", image, "--label", "theseus.commit=" + commit}
	env := os.Environ()
	for _, name := range slices.Sorted(maps.Keys(settings)) {
		args = append(args, "--build-arg", name) // only the name, Docker finds the value in env
		env = append(env, name+"="+settings[name])
	}

	cmd := exec.CommandContext(ctx, "docker", append(args, "-")...) // "-" reads the tar from stdin
	cmd.Env = env
	cmd.Stdin = bytes.NewReader(files)
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker build: %w", err)
	}
	return nil
}
