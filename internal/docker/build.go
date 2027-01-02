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
	"strings"
)

const commitLabel = "theseus.commit" // only Theseus puts this on an image

// Build makes an image from a tar of files. Docker's progress goes to log.
func Build(ctx context.Context, image, commit string, settings map[string]string, files []byte, log io.Writer) error {
	args := []string{"build", "-t", image, "--label", commitLabel + "=" + commit}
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

// Builds lists the commits of app that have an image on this computer.
func Builds(ctx context.Context, app string) ([]string, error) {
	out, err := run(ctx, "image", "ls", "--format", "{{.Tag}}",
		"--filter", "reference="+app+":*", "--filter", "label="+commitLabel)
	return strings.Fields(out), err
}

// DeleteBuild removes one image. Docker refuses if any container uses it, even a stopped one.
func DeleteBuild(ctx context.Context, app, commit string) error {
	_, err := run(ctx, "image", "rm", app+":"+commit)
	return err
}
