package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/Yengner/theseus/internal/api"
	"github.com/Yengner/theseus/internal/docker"
	"github.com/Yengner/theseus/internal/fingerprint"
	"github.com/Yengner/theseus/internal/github"
	"github.com/Yengner/theseus/internal/gitrepo"
	"github.com/Yengner/theseus/internal/health"
	"github.com/Yengner/theseus/internal/key"
	"github.com/Yengner/theseus/internal/precheck"
	"github.com/Yengner/theseus/internal/routes"
	"github.com/Yengner/theseus/internal/ship"
)

// shipCommit puts the last commit in front of users, and keeps a healthy copy behind it.
func shipCommit(ctx context.Context, out io.Writer, client *api.Client, service, despite, unchecked string) error {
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

	title, err := gitrepo.Title(ctx, p.root, commit)
	if err != nil {
		return err
	}
	settings, err := readSettings(filepath.Join(p.root, p.cfg.Run.EnvFile), p.cfg.Run.Args)
	if err != nil {
		return err
	}

	s := &shipping{
		project: p, commit: commit, despite: despite, unchecked: unchecked, full: full, initial: state.Router.Running,
		app: copyOf{service: service, health: p.cfg.Health, settings: settings},
	}
	s.recorder = newRecorder(client, out, service, api.Run{Commit: commit, Title: title, Unchecked: unchecked}, settings)
	err = s.stations(ctx)
	s.finish(s.ending(ctx, err))
	return err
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

// askGitHub refuses a commit that isn't merged or didn't pass. The rules come from main on
// GitHub, so a branch can't change the rules it's judged by.
func (s *shipping) askGitHub(ctx context.Context, out io.Writer) error {
	if s.unchecked != "" {
		fmt.Fprintln(out, "didn't ask GitHub, because you said:", s.unchecked)
		return nil
	}
	data, err := github.FileOnMain(ctx, s.root, "theseus.yaml")
	if err != nil {
		return err
	}
	cfg, err := fingerprint.ParseConfig("theseus.yaml on GitHub", data)
	if err != nil {
		return err
	}
	rules := cfg.Ship
	if rules.Check == "" {
		fmt.Fprintln(out, "warning: theseus.yaml on GitHub has no ship rules, so nobody asked if this passed")
		return nil
	}

	if err := github.OnBranch(ctx, s.root, s.full, rules.Branch); err != nil {
		return err
	}
	fmt.Fprintf(out, "%s is on %s, waiting for %q to pass\n", s.full, rules.Branch, rules.Check)
	if err := github.WaitForCheck(ctx, s.root, s.full, rules.Check); err != nil {
		return err
	}
	fmt.Fprintf(out, "%q passed\n", rules.Check)
	return nil
}

// shipping is one ship on its way through the stations.
type shipping struct {
	despite   string // why a person wants to ship when nobody can tell if it works
	unchecked string // why a person wants to ship without asking GitHub
	inCanary  bool   // some visitors may be on the new copy
	*project
	*recorder
	commit  string
	full    string
	initial api.Versions
	app     copyOf
	blocked bool // GitHub said no
	live    bool // visitors are on the new copy
}

// stations sends the commit through each step, and stops at the first one that fails.
func (s *shipping) stations(ctx context.Context) error {
	err := s.step("Ask GitHub", func(out io.Writer) error { return s.askGitHub(ctx, out) })
	if err != nil {
		s.blocked = true
		return err
	}

	err = s.step("Build", func(out io.Writer) (err error) {
		// The commit GitHub checked, even if you committed since.
		s.app.image, err = buildImage(ctx, out, out, s.full)
		return err
	})
	if err != nil {
		return err
	}

	next := api.Version{Commit: s.commit}
	err = s.step("Start the new copy", func(out io.Writer) (err error) {
		// The router reads this when visitors switch, so it knows about new pages.
		keyFile, err := key.Path()
		if err != nil {
			return err
		}
		mapFile := filepath.Join(filepath.Dir(keyFile), s.app.service, "maps", s.commit+".json")
		if err := s.saveMap(ctx, mapFile, s.full); err != nil {
			return err
		}
		if next.Port, err = freePort(ctx, s.client); err != nil {
			return err
		}
		return s.start(ctx, out, next.Port)
	})
	if err != nil {
		return err
	}

	saved, err := s.client.Versions(ctx, s.app.service)
	if err != nil {
		return cleanUp(ctx, s.app.service, next.Port, err)
	}
	first := saved == (api.Versions{})
	err = s.step("Check each feature", func(out io.Writer) error {
		if err := s.checkFeatures(ctx, out, next.Port, first); err != nil {
			return cleanUp(ctx, s.app.service, next.Port, err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if first {
		return s.firstShip(ctx, next)
	}

	err = s.step("Canary", func(out io.Writer) error { return s.tryCanary(ctx, out, next) })
	if err != nil {
		return err
	}

	var retire api.Version
	var after api.Versions
	err = s.step("Switch visitors", func(out io.Writer) error {
		// Building takes a while, so look again before deciding.
		state, err := freshState(ctx, s.client, s.app.service)
		if err != nil {
			return s.drop(ctx, next.Port, err)
		}
		if state.Router.Running != s.initial {
			return errors.New("versions changed during the build, so nothing was stopped. Check theseus versions " + s.app.service)
		}
		d := ship.Decide(state)
		printDecision(out, d)

		after, retire = ship.Next(state.Router.Running, next, len(d.Problems) == 0)
		if err := s.switchTo(ctx, out, after); err != nil {
			return err
		}
		return s.endCanary(ctx) // the canary is new now, so nobody moves
	})
	if err != nil {
		return err
	}

	err = s.step("Stop the spare copy", func(out io.Writer) error {
		time.Sleep(5 * time.Second) // let the last visits finish
		// A manual switch during the grace period may need the retiring copy again.
		state, err := freshState(ctx, s.client, s.app.service)
		if err != nil {
			return fmt.Errorf("shipped, but could not verify the router again. Nothing was stopped: %w", err)
		}
		if state.Router.Running != after {
			return errors.New("versions changed after shipping, so nothing was stopped")
		}

		stopped, err := docker.StopApp(ctx, s.app.service, retire.Port)
		switch {
		case err != nil:
			return fmt.Errorf("shipped, but couldn't stop %s: %w", retire.Commit, err)
		case stopped:
			fmt.Fprintf(out, "stopped %s\n", retire.Commit)
		default:
			fmt.Fprintf(out, "nothing uses port %d now. Theseus didn't start it, so stop it yourself\n", retire.Port)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return s.step("Delete old images", func(out io.Writer) error {
		s.deleteOldImages(ctx, out, after)
		return nil // visitors already have the release, so a full disk isn't a failed ship
	})
}

// deleteOldImages removes every build of this app except the two that are running.
func (s *shipping) deleteOldImages(ctx context.Context, out io.Writer, running api.Versions) {
	app, _, _ := strings.Cut(s.app.image, ":")
	commits, err := docker.Builds(ctx, app)
	if err != nil {
		fmt.Fprintln(out, "couldn't look for old images:", err)
		return
	}
	for _, commit := range commits {
		if commit == running.New.Commit || commit == running.Old.Commit {
			continue
		}
		if err := docker.DeleteBuild(ctx, app, commit); err != nil {
			fmt.Fprintf(out, "kept %s: %v\n", commit, err) // Docker says no if a container uses it
			continue
		}
		fmt.Fprintln(out, "deleted", commit)
	}
}

// checkFeatures visits every page on the new copy, before any visitor can.
func (s *shipping) checkFeatures(ctx context.Context, out io.Writer, port int, first bool) error {
	snap, err := gitrepo.Open(ctx, s.root, s.commit)
	if err != nil {
		return err
	}
	today := map[string]int{} // feature -> the port people use for it now
	if !first {
		state, err := freshState(ctx, s.client, s.app.service)
		if err != nil {
			return err
		}
		today = portsToday(state)
	}

	visit, missing := routes.Examples(s.cfg, snap.Blobs())
	var broken, unsure []string
	for _, name := range slices.Sorted(maps.Keys(visit)) {
		for _, address := range visit[name] {
			next, note := precheck.Visit(ctx, port, address), ""
			switch {
			case next.OK() && next.NeedsLogin():
				note = ", only saw the login check"
			case next.OK():
			case today[name] != 0 && !precheck.Broke(next, precheck.Visit(ctx, today[name], address)):
				note = ", but people get that today too, so this proves nothing"
				unsure = append(unsure, name+" "+address)
			default:
				note = ", BROKEN"
				broken = append(broken, name+" "+address)
			}
			fmt.Fprintf(out, "%-14s %s  %s%s\n", name, address, next, note)
		}
	}
	for _, page := range missing {
		fmt.Fprintf(out, "NOT CHECKED: %s needs an example under \"try\" in theseus.yaml\n", page)
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if len(broken) > 0 {
		return fmt.Errorf("broken on the new copy: %s", strings.Join(broken, ", "))
	}
	if len(unsure) > 0 && s.despite != "" {
		fmt.Fprintf(out, "can't tell if %s works, shipping anyway: %s\n", strings.Join(unsure, ", "), s.despite)
		return nil
	}
	if len(unsure) > 0 {
		return fmt.Errorf("can't tell if this release works, because it's failing for people today too: %s. "+
			"Something outside may be down. Try again when it's back. %s", strings.Join(unsure, ", "), despiteHint)
	}
	return nil
}

// portsToday says which copy answers each feature. It leaves out a feature if that copy is down.
func portsToday(state api.AppState) map[string]int {
	r := state.Router
	ports := map[string]int{}
	for _, f := range r.Features {
		onOld := slices.ContainsFunc(state.Pins, func(p api.OnOld) bool { return p.Feature == f.Name })
		switch {
		case !onOld && r.NewUp:
			ports[f.Name] = r.Running.New.Port
		case r.OldUp:
			ports[f.Name] = r.Running.Old.Port
		}
	}
	return ports
}

// firstShip starts a second copy of the same commit, so there's a backup from day one.
func (s *shipping) firstShip(ctx context.Context, first api.Version) error {
	backup := api.Version{Commit: first.Commit}
	err := s.step("Start a backup copy", func(out io.Writer) (err error) {
		if backup.Port, err = freePort(ctx, s.client, first.Port); err != nil {
			return cleanUp(ctx, s.app.service, first.Port, err)
		}
		if err := s.start(ctx, out, backup.Port); err != nil {
			return cleanUp(ctx, s.app.service, first.Port, err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return s.step("Switch visitors", func(out io.Writer) error {
		return s.switchTo(ctx, out, api.Versions{New: first, Old: backup})
	})
}

// start runs a copy that no visitor can reach yet. If it isn't healthy, it's removed.
func (s *shipping) start(ctx context.Context, out io.Writer, port int) error {
	fmt.Fprintf(out, "starting it on port %d, no visitors yet\n", port)
	if err := s.app.start(ctx, port); err != nil {
		return cleanUp(ctx, s.app.service, port, err)
	}
	fmt.Fprintf(out, "%s answers, so it's healthy\n", s.app.health)
	return nil
}

// switchTo moves visitors. The new copy may have some from here on, so an error never stops it.
func (s *shipping) switchTo(ctx context.Context, out io.Writer, v api.Versions) error {
	if err := s.client.SetVersions(ctx, s.app.service, v); err != nil {
		return fmt.Errorf("not sure the hub saved it, so nothing was stopped. Check: theseus versions %s: %w", s.app.service, err)
	}
	if err := waitForRouter(ctx, s.client, s.app.service, v); err != nil {
		return err
	}
	s.live = true
	fmt.Fprintf(out, "shipped: new is %s, old is %s\n", v.New.Commit, v.Old.Commit)
	return nil
}

// ending turns how the ship went into one word for the runs page.
func (s *shipping) ending(ctx context.Context, err error) string {
	switch {
	case s.live: // even if a later step failed, visitors have the new version
		return api.RunShipped
	case ctx.Err() != nil:
		return api.RunStopped
	case s.blocked:
		return api.RunBlocked
	case err != nil:
		return api.RunFailed
	}
	return api.RunShipped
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
	return fmt.Errorf("not shipped, and users saw nothing: %w", removeCopy(ctx, service, port, why))
}

// removeCopy stops a copy, and adds the last lines it printed to the reason.
func removeCopy(ctx context.Context, service string, port int, why error) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	logs := docker.AppLogs(ctx, service, port)
	if _, err := docker.StopApp(ctx, service, port); err != nil {
		why = errors.Join(why, err)
	}
	return fmt.Errorf("%w\n%s", why, logs)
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
