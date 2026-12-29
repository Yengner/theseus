package docker

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/Yengner/theseus/internal/agent"
)

// Runtime runs each service as one Docker container names "theseus-<service>"
type Runtime struct {
	Ports map[string]string // service -> "8080:80" (host:container)
}

// Compile-time check that Runtime satifies agent.Runtime
var _ agent.Runtime = (*Runtime)(nil)

const (
	serviceLabel = "theseus.service"
	imageLabel   = "theseus.image"
)

// `Pull` downloads an image so a later start does not have to
func (r *Runtime) Pull(ctx context.Context, image string) error {
	_, err := run(ctx, "pull", image)
	return err
}

// `Running` returns the image of the running container or "" if none is running.
func (r *Runtime) Running(ctx context.Context, service string) (string, error) {
	out, err := run(ctx, "ps",
		"--filter", "label="+serviceLabel+"="+service,
		"--filter", "label="+imageLabel,
		"--format", `{{.Label "`+imageLabel+`"}}`)

	if err != nil {
		return "", err
	}
	images := strings.Fields(out)
	switch len(images) {
	case 0:
		return "", nil
	case 1:
		return images[0], nil
	default:
		return "", fmt.Errorf("%d containers running for %s, expected 1", len(images), service)
	}
}

// `Stop` stops the running container if any.
func (r *Runtime) Stop(ctx context.Context, service string) error {
	// Ship copies share the service name. Only the agent sets the image label.
	out, err := run(ctx, "ps", "-aq",
		"--filter", "label="+serviceLabel+"="+service,
		"--filter", "label="+imageLabel)
	if err != nil {
		return err
	}
	for _, id := range strings.Fields(out) {
		if _, err := run(ctx, "stop", id); err != nil {
			return err
		}
		if _, err := run(ctx, "rm", id); err != nil {
			return err
		}
	}
	return nil
}

// `Start` runs a new container with the given image.
func (r *Runtime) Start(ctx context.Context, service, image string) error {
	args := []string{"run", "-d",
		"--name", containerName(service),
		"--label", serviceLabel + "=" + service,
		"--label", imageLabel + "=" + image,
	}
	if port, ok := r.Ports[service]; ok {
		args = append(args, "-p", port)
	}
	_, err := run(ctx, append(args, image)...)
	return err
}

// containerName returns the name of the container for a service.
func containerName(service string) string {
	return "theseus-" + service + "-" + strconv.FormatInt(time.Now().UnixNano(), 36)
}

// `run` exectues a docker command and returned its trimmed outputs.
func run(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "docker", args...)
	// Capture stdout and stderr so we can return them in case of error.
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	// Run the command and return its output or an error with stderr included.
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("docker %s: %w: %s", args[0], err, strings.TrimSpace(errOut.String()))
	}
	return strings.TrimSpace(out.String()), nil
}
