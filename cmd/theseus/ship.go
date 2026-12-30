package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os/signal"
	"path/filepath"
	"slices"
	"syscall"
	"time"

	"github.com/Yengner/theseus/internal/api"
	"github.com/Yengner/theseus/internal/docker"
	"github.com/Yengner/theseus/internal/github"
	"github.com/Yengner/theseus/internal/gitrepo"
	"github.com/Yengner/theseus/internal/health"
	"github.com/Yengner/theseus/internal/ship"
)

// shipCommit puts the last commit in front of users, and keeps a healthy copy behind it.
func shipCommit(ctx context.Context, out io.Writer, client *api.Client, service string) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM) // Ctrl+C still cleans up
	defer stop()

	state, err := freshState(ctx, client, service)
	if err != nil {
		return err
	}
	p, err := openProject(ctx)
	if err != nil {
		return err
	}
	// Keep the full SHA for GitHub and the build. The router displays a short ID.
	full, err := gitrepo.FullCommit(ctx, p.root, "HEAD")
	if err != nil {
		return err
	}
	commit, err := gitrepo.Commit(ctx, p.root, full)
	if err != nil {
		return err
	}
	if state.Router.Running.New.Commit == commit {
		return fmt.Errorf("%s is already new. Commit your changes first", commit)
	}

	if err := p.askGitHub(ctx, out, full); err != nil {
		return err
	}

	initial := state.Router.Running
	saved, err := client.Versions(ctx, service)
	if err != nil {
		return err
	}
	settings, err := readSettings(filepath.Join(p.root, p.cfg.Run.EnvFile), p.cfg.Run.Args)
	if err != nil {
		return err
	}

	image, err := buildImage(ctx, out, full)
	if err != nil {
		return err
	}
	c := copyOf{service: service, image: image, health: p.cfg.Health, settings: settings}
	port, err := freePort(ctx, client)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "starting it on port %d, no visitors yet\n", port)
	if err := c.start(ctx, port); err != nil {
		return cleanUp(ctx, service, port, err)
	}
	if saved == (api.Versions{}) {
		return firstShip(ctx, out, client, c, api.Version{Commit: commit, Port: port})
	}

	// Building takes a while, so look again before deciding.
	state, err = freshState(ctx, client, service)
	if err != nil {
		return cleanUp(ctx, service, port, err)
	}
	if state.Router.Running != initial {
		return errors.New("versions changed during the build, so nothing was stopped. Check theseus versions " + service)
	}

	decision := ship.Decide(state)
	printDecision(out, decision)
	candidate := api.Version{Commit: commit, Port: port}
	promote := len(decision.Problems) == 0
	after, retire := ship.Next(initial, candidate, promote)

	// From here on, the new copy may have visitors, so an error never stops it.
	if err := client.SetVersions(ctx, service, after); err != nil {
		return fmt.Errorf("not sure the hub saved it, so nothing was stopped. Check: theseus versions %s: %w", service, err)
	}
	if err := waitForRouter(ctx, client, service, after); err != nil {
		return err
	}
	fmt.Fprintf(out, "shipped: new is %s, old is %s\n", after.New.Commit, after.Old.Commit)

	time.Sleep(5 * time.Second) // let the last visits finish
	// A manual switch during the grace period may need the retiring copy again.
	state, err = freshState(ctx, client, service)
	if err != nil {
		return fmt.Errorf("shipped, but could not verify the router again. Nothing was stopped: %w", err)
	}
	if state.Router.Running != after {
		return errors.New("versions changed after shipping, so nothing was stopped")
	}

	stopped, err := docker.StopApp(ctx, service, retire.Port)
	switch {
	case err != nil:
		return fmt.Errorf("shipped, but couldn't stop %s: %w", retire.Commit, err)
	case stopped:
		fmt.Fprintf(out, "stopped %s\n", retire.Commit)
	default:
		fmt.Fprintf(out, "the router moved off port %d. No matching Theseus container found, so check it manually\n", retire.Port)
	}
	return nil
}

// freshState fails if the router is quiet, because then nobody can confirm a swap.
func freshState(ctx context.Context, client *api.Client, service string) (api.AppState, error) {
	state, err := client.AppState(ctx, service)
	if err != nil {
		return state, err
	}
	if state.SecondsAgo > 10 {
		return state, fmt.Errorf("the router last reported %d seconds ago. Start it first", state.SecondsAgo)
	}
	if state.Router.Running == (api.Versions{}) {
		return state, errors.New("the router didn't say what it's running. Restart it with the latest code")
	}
	if err := state.Router.Running.Check(); err != nil {
		return state, fmt.Errorf("invalid router report: %w", err)
	}
	return state, nil
}

// freePort finds a port that no app uses. Also skips the ones in busy.
func freePort(ctx context.Context, client *api.Client, busy ...int) (int, error) {
	taken, err := client.Ports(ctx) // includes apps that are stopped right now
	if err != nil {
		return 0, err
	}
	taken = append(taken, busy...)
	for port := 3001; port <= 3020; port++ {
		if slices.Contains(taken, port) {
			continue
		}
		l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err == nil {
			l.Close()
			return port, nil
		}
	}
	return 0, errors.New("ports 3001 to 3020 are all busy")
}

// copyOf is what it takes to start a copy of the app.
type copyOf struct {
	service, image, health string
	settings               map[string]string
}

// start runs a copy and waits until it answers.
func (c copyOf) start(ctx context.Context, port int) error {
	if err := docker.StartApp(ctx, c.service, c.image, port, c.settings); err != nil {
		return err
	}
	hc := health.New(nil)
	return waitFor(ctx, 60*time.Second, "the new copy never became healthy", func(ctx context.Context) bool {
		return hc.Up(ctx, fmt.Sprintf("http://127.0.0.1:%d%s", port, c.health))
	})
}

// askGitHub refuses a commit that isn't merged or didn't pass, if theseus.yaml asks for that.
func (p *project) askGitHub(ctx context.Context, out io.Writer, full string) error {
	rules := p.cfg.Ship
	if rules.Check == "" {
		fmt.Fprintln(out, "warning: theseus.yaml has no ship rules, so nobody asked GitHub if this passed")
		return nil
	}
	if err := github.OnBranch(ctx, p.root, full, rules.Branch); err != nil {
		return err
	}
	fmt.Fprintf(out, "%s is on %s, waiting for %q to pass\n", full, rules.Branch, rules.Check)
	if err := github.WaitForCheck(ctx, p.root, full, rules.Check); err != nil {
		return err
	}
	fmt.Fprintf(out, "%q passed\n", rules.Check)
	return nil
}

// firstShip starts a second copy of the same commit, so there's a backup from day one.
func firstShip(ctx context.Context, out io.Writer, client *api.Client, c copyOf, first api.Version) error {
	port, err := freePort(ctx, client, first.Port)
	if err != nil {
		return cleanUp(ctx, c.service, first.Port, err)
	}
	fmt.Fprintf(out, "first ship, so starting a backup copy on port %d\n", port)
	if err := c.start(ctx, port); err != nil {
		return cleanUp(ctx, c.service, first.Port, cleanUp(ctx, c.service, port, err))
	}

	both := api.Versions{New: first, Old: api.Version{Commit: first.Commit, Port: port}}
	if err := client.SetVersions(ctx, c.service, both); err != nil {
		return fmt.Errorf("not sure the hub saved it. Check: theseus versions %s: %w", c.service, err)
	}
	if err := waitForRouter(ctx, client, c.service, both); err != nil {
		return err
	}
	fmt.Fprintf(out, "shipped: new and old are both %s\n", first.Commit)
	return nil
}

// waitForRouter waits until the router says it uses v.
func waitForRouter(ctx context.Context, client *api.Client, service string, v api.Versions) error {
	return waitFor(ctx, 20*time.Second, "the router didn't confirm the swap, so nothing was stopped. Check: theseus versions "+service, func(ctx context.Context) bool {
		state, err := client.AppState(ctx, service)
		return err == nil && state.SecondsAgo <= 10 && state.Router.Running == v
	})
}

// waitFor asks done every half second until it says yes or time runs out.
func waitFor(ctx context.Context, limit time.Duration, problem string, done func(context.Context) bool) error {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	for !done(ctx) {
		select {
		case <-ctx.Done():
			return errors.New(problem)
		case <-time.After(500 * time.Millisecond):
		}
	}
	return nil
}

// cleanUp removes a copy that never got visitors, and explains why.
func cleanUp(ctx context.Context, service string, port int, why error) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	logs := docker.AppLogs(ctx, service, port)
	if _, err := docker.StopApp(ctx, service, port); err != nil {
		why = errors.Join(why, err)
	}
	return fmt.Errorf("not shipped, and users saw nothing: %w\n%s", why, logs)
}

// printReady shows what ship would do with today's versions. It changes nothing.
func printReady(ctx context.Context, out io.Writer, client *api.Client, service string) error {
	state, err := client.AppState(ctx, service)
	if err != nil {
		return err
	}
	printDecision(out, ship.Decide(state))
	return nil
}

func printDecision(out io.Writer, d ship.Decision) {
	if len(d.Problems) == 0 {
		fmt.Fprintln(out, "new is healthy, so it becomes old")
	} else {
		fmt.Fprintln(out, "old stays, because:")
		for _, p := range d.Problems {
			fmt.Fprintln(out, "  -", p)
		}
	}
	if d.Warning != "" {
		fmt.Fprintln(out, "warning:", d.Warning)
	}
}
