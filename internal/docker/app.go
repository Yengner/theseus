package docker

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

const (
	portLabel  = "theseus.port"
	insidePort = "3000" // where the app listens inside its container
)

// StartApp runs one copy of an app on a port that only this machine can reach.
func StartApp(ctx context.Context, service, image string, port int) error {
	p := strconv.Itoa(port)
	name := strings.ReplaceAll(image, ":", "-") + "-" + p
	_, err := run(ctx, "run", "-d", "--name", name,
		"--restart", "unless-stopped", // come back after a crash or a reboot
		"--label", serviceLabel+"="+service, "--label", portLabel+"="+p,
		"-p", "127.0.0.1:"+p+":"+insidePort, image)
	return err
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
