package docker

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

const (
	portLabel  = "theseus.port"
	insidePort = "3000" // where the app listens inside its container
)

// StartApp runs one copy of an app on a port that only this machine can reach.
func StartApp(ctx context.Context, service, image string, port int, settings map[string]string) error {
	p := strconv.Itoa(port)
	args := []string{"run", "-d", "--name", strings.ReplaceAll(image, ":", "-") + "-" + p,
		"--restart", "unless-stopped", // come back after a crash or a reboot
		"--label", serviceLabel + "=" + service, "--label", portLabel + "=" + p,
		"-p", "127.0.0.1:" + p + ":" + insidePort}
	env := os.Environ()
	for name, value := range settings {
		args = append(args, "-e", name) // only the name, Docker finds the value in env
		env = append(env, name+"="+value)
	}

	cmd := exec.CommandContext(ctx, "docker", append(args, image)...)
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("docker run: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// StopApp removes the copy on port. It returns false if Theseus didn't start it.
func StopApp(ctx context.Context, service string, port int) (bool, error) {
	id, err := findApp(ctx, service, port)
	if err != nil || id == "" {
		return false, err
	}
	if _, err := run(ctx, "stop", id); err != nil { // lets it finish what it's doing
		return true, err
	}
	_, err = run(ctx, "rm", id)
	return true, err
}

// AppLogs returns the last lines a copy printed.
func AppLogs(ctx context.Context, service string, port int) string {
	id, err := findApp(ctx, service, port)
	if err != nil || id == "" {
		return ""
	}
	out, _ := exec.CommandContext(ctx, "docker", "logs", "--tail", "20", id).CombinedOutput()
	return string(out)
}

func findApp(ctx context.Context, service string, port int) (string, error) {
	return run(ctx, "ps", "-aq",
		"--filter", "label="+serviceLabel+"="+service,
		"--filter", fmt.Sprintf("label=%s=%d", portLabel, port))
}
