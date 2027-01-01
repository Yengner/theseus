package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/Yengner/theseus/internal/api"
	"github.com/Yengner/theseus/internal/gitrepo"
	"github.com/Yengner/theseus/internal/key"
	"github.com/Yengner/theseus/internal/routes"
)

// fullLength is how many words a command has when it names the app.
var fullLength = map[string]int{
	"ship": 2, "ready": 2, "versions": 2, "status": 2, "pins": 2,
	"pin": 4, "unpin": 4, "use": 4,
}

// addService fills in the app's name when you're inside its folder.
func addService(ctx context.Context, args []string) []string {
	if len(args) == 0 || len(args) != fullLength[args[0]]-1 {
		return args
	}
	p, err := openProject(ctx)
	if err != nil {
		return args
	}
	return append([]string{args[0], p.service()}, args[1:]...)
}

// service is the app's name in the hub.
func (p *project) service() string { return strings.ToLower(p.cfg.App) }

// start runs this app's router, and the hub if nobody else is running it.
func start(ctx context.Context, out io.Writer, client *api.Client) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := checkConfig(ctx, out); errors.Is(err, os.ErrNotExist) {
		return errors.New("there's no theseus.yaml here. Try: theseus init")
	} else if err != nil {
		return fmt.Errorf("%w. Try: theseus update", err)
	}
	p, err := openProject(ctx)
	if err != nil {
		return err
	}
	service := p.service()
	if service == "" || service == "." || service == ".." || filepath.Base(service) != service {
		return fmt.Errorf("invalid app name %q in theseus.yaml", service)
	}
	hubURL := strings.TrimRight(os.Getenv("THESEUS_HUB"), "/")
	if hubURL == "" {
		hubURL = "http://127.0.0.1:7070"
	}
	if state, err := client.AppState(ctx, service); err == nil && state.SecondsAgo <= 5 {
		return fmt.Errorf("%s is already running in another window", service)
	}

	if err := key.Create(); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	keyFile, err := key.Path()
	if err != nil {
		return err
	}
	home := filepath.Dir(keyFile) // ~/.theseus
	mapFile, err := p.saveMap(ctx, filepath.Join(home, service))
	if err != nil {
		return err
	}

	if _, err := client.Ports(ctx); err != nil {
		if hubURL != "http://127.0.0.1:7070" {
			return fmt.Errorf("can't reach the configured hub at %s: %w", hubURL, err)
		}
		if conn, dialErr := net.DialTimeout("tcp", "127.0.0.1:7070", time.Second); dialErr == nil {
			conn.Close()
			return fmt.Errorf("port 7070 is in use but /v1/ports failed. Check whether the hub needs restarting: %w", err)
		}
		hub, err := program(ctx, "theseus-hub", "-db", filepath.Join(home, "hub.db"))
		if err != nil {
			return err
		}
		if err := hub.Start(); err != nil {
			return err
		}
		// Only stop a hub started by this command. Always reap the child.
		defer func() {
			stop()
			hub.Wait()
		}()
		if err := waitFor(ctx, 5*time.Second, "the hub didn't start", func(ctx context.Context) bool {
			_, err := client.Ports(ctx)
			return err == nil
		}); err != nil {
			return err
		}
		fmt.Fprintln(out, "this window also runs the hub, so keep it open")
	}

	addr, err := freeAddr()
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "\n  app        http://%s\n  dashboard  %s/apps/%s\n  stop       Ctrl+C\n\n", addr, hubURL, service)
	router, err := program(ctx, "theseus-router", "-service", service, "-map", mapFile,
		"-health", p.cfg.Health, "-state", home, "-addr", addr)
	if err != nil {
		return err
	}
	if p.cfg.Ship.Check != "" { // without GitHub there's nothing to watch
		secret, err := key.Load() // it may have been created a moment ago
		if err != nil {
			return err
		}
		go p.watchGitHub(ctx, api.NewClient(hubURL, secret), service)
	}
	if err := router.Run(); err != nil && ctx.Err() == nil {
		return fmt.Errorf("the router stopped: %w", err)
	}
	return nil
}

// saveMap writes the feature map for the router, so nobody has to run "theseus map".
func (p *project) saveMap(ctx context.Context, folder string) (string, error) {
	snap, err := gitrepo.Open(ctx, p.root, "HEAD")
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(routes.NewMap(p.cfg, snap.Blobs()))
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return "", err
	}
	file := filepath.Join(folder, "map.json")
	return file, os.WriteFile(file, data, 0o644)
}

// program finds one of Theseus's own programs, next to this one or on the PATH.
func program(ctx context.Context, name string, args ...string) (*exec.Cmd, error) {
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	file := filepath.Join(filepath.Dir(self), name)
	if _, err := os.Stat(file); err != nil {
		if file, err = exec.LookPath(name); err != nil {
			return nil, fmt.Errorf("%s isn't installed. In the Theseus folder, run: go install ./cmd/...", name)
		}
	}
	cmd := exec.CommandContext(ctx, file, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd, nil
}

// freeAddr gives each app its own address, starting at 8090.
func freeAddr() (string, error) {
	for port := 8090; port < 8100; port++ {
		addr := fmt.Sprintf("127.0.0.1:%d", port)
		if l, err := net.Listen("tcp", addr); err == nil {
			l.Close()
			return addr, nil
		}
	}
	return "", errors.New("ports 8090 to 8099 are all busy")
}
