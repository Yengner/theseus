package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/Yengner/theseus/internal/api"
	"github.com/Yengner/theseus/internal/key"
)

const usage = `usage:
	theseus deploy <service> <image>   set the version that should run
	theseus status <service>           show what's wanted, what's running, and recent plans
	theseus fingerprint [commit]       show a code for each feature in theseus.yaml
	theseus changed <old> [new]        show which features changed between two commits
	theseus pin <service> <feature> <reason>    send a feature to the old version
	theseus unpin <service> <feature> <reason>  send it back to the new version
	theseus pins <service>             list what is on the old version
	theseus init                    write a first theseus.yaml for this app
	theseus routes                  list every address and its feature
	theseus check                   make sure theseus.yaml matches the app
	theseus split <name> <address>  give one address its own feature
	theseus update                  add new pages and drop deleted ones
	theseus merge <into> <from>...  join features, or rename one
	theseus map                     write theseus.map.json for the router
	theseus share <feature>         only a person can switch it
	theseus unshare <feature>       let the router switch it
	theseus key                     make the secret key that changes need
	theseus versions <service>         show which copy is new and which is old
	theseus use <service> <new> <old>  switch copies by hand, each like 8a1baf1d02c3@3003
	theseus ship <service>             build and switch to the last commit
	theseus ready <service>            show whether new is healthy enough to become old
	theseus build                   build an image of the last commit
Set THESEUS_HUB to use a hub other than http://127.0.0.1:7070.`

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "theseus:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	hubURL := os.Getenv("THESEUS_HUB")
	if hubURL == "" {
		hubURL = "http://127.0.0.1:7070"
	}
	secret, keyErr := key.Load()
	client := api.NewClient(hubURL, secret)
	ctx := context.Background()

	switch {
	case len(args) == 2 && args[0] == "ship":
		if keyErr != nil {
			return keyErr
		}
		return shipCommit(ctx, out, client, args[1])
	case len(args) == 1 && args[0] == "build":
		_, err := buildImage(ctx, out)
		return err
	case len(args) == 1 && args[0] == "key":
		return makeKey(out)
	case len(args) == 1 && args[0] == "init":
		return initConfig(ctx, out)
	case len(args) == 1 && args[0] == "routes":
		return printRoutes(ctx, out)
	case len(args) == 3 && args[0] == "split":
		return splitFeature(ctx, out, args[1], args[2])
	case len(args) == 1 && args[0] == "update":
		return updateConfig(ctx, out)
	case len(args) >= 3 && args[0] == "merge":
		return mergeFeatures(ctx, out, args[1], args[2:])
	case len(args) == 1 && args[0] == "check":
		return checkConfig(ctx, out)
	case len(args) == 1 && args[0] == "map":
		return writeMap(ctx, out)
	case len(args) == 2 && (args[0] == "share" || args[0] == "unshare"):
		return setShared(ctx, out, args[1], args[0] == "share")
	case len(args) == 4 && (args[0] == "pin" || args[0] == "unpin"):
		change := api.PinChange{Feature: args[2], Pinned: args[0] == "pin", Reason: args[3]}
		if err := client.ChangePin(ctx, args[1], change); err != nil {
			return err
		}
		fmt.Fprintf(out, "%s: %s %sned\n", args[1], args[2], args[0])
		return nil

	case len(args) == 2 && args[0] == "pins":
		features, err := client.Pins(ctx, args[1])
		if err != nil {
			return err
		}
		if len(features) == 0 {
			fmt.Fprintln(out, "nothing is pinned")
		}
		for _, f := range features {
			fmt.Fprintln(out, f)
		}
		return nil
	case len(args) == 3 && args[0] == "deploy":
		service, image := args[1], args[2]
		if err := client.Deploy(ctx, service, image); err != nil {
			return err
		}
		fmt.Fprintf(out, "%s should now run %s\ncheck on it with: theseus status %s\n", service, image, service)
		return nil

	case len(args) == 2 && args[0] == "versions":
		return printVersions(ctx, out, client, args[1])
	case len(args) == 4 && args[0] == "use":
		return useVersions(ctx, out, client, args[1], args[2], args[3])
	case len(args) == 2 && args[0] == "ready":
		return printReady(ctx, out, client, args[1])

	case len(args) == 2 && args[0] == "status":
		st, err := client.Status(ctx, args[1])
		if err != nil {
			return err
		}
		return printStatus(out, st, time.Now())

	case len(args) == 1 && args[0] == "fingerprint":
		return printFingerprints(ctx, out, "HEAD")
	case len(args) == 2 && args[0] == "fingerprint":
		return printFingerprints(ctx, out, args[1])
	case len(args) == 2 && args[0] == "changed":
		return printChanged(ctx, out, args[1], "HEAD")
	case len(args) == 3 && args[0] == "changed":
		return printChanged(ctx, out, args[1], args[2])
	default:
		return errors.New(usage)
	}
}

// printStatus takes the current time so tests can pick one.
func printStatus(out io.Writer, st *api.ServiceStatus, now time.Time) error {
	fmt.Fprintf(out, "%s\n  wanted:   %s\n", st.Service, orNothing(st.Desired))
	if st.LastSeen == nil {
		fmt.Fprintln(out, "  running:  unknown, the agent has never checked in")
	} else {
		fmt.Fprintf(out, "  running:  %s", orNothing(st.Running))
		if st.Running != "" && st.Healthy {
			fmt.Fprint(out, ", healthy")
		} else if st.Running != "" {
			fmt.Fprint(out, ", NOT healthy")
		}
		fmt.Fprintf(out, " (seen %s)\n", ago(*st.LastSeen, now))
	}
	if len(st.Plans) == 0 {
		return nil
	}
	if last := st.Plans[0]; last.Status == api.StatusFailed || last.Status == api.StatusRolledBack {
		fmt.Fprintf(out, "  last try: %s, %s\n", last.To, last.Status)
	}

	fmt.Fprintln(out)
	tw := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "PLAN\tFROM\tTO\tSTATUS\tCREATED\tREASON")
	for _, p := range st.Plans {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n",
			p.ID, orNothing(p.From), orNothing(p.To), p.Status, ago(p.CreatedAt, now), oneLine(p.Reason))
	}
	return tw.Flush()
}

func orNothing(image string) string {
	if image == "" {
		return "nothing"
	}
	return image
}

func ago(t, now time.Time) string {
	return now.Sub(t).Round(time.Second).String() + " ago"
}

// oneLine keeps a long Docker error from breaking the table.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// makeKey creates the key if there isn't one. It never prints the key itself.
func makeKey(out io.Writer) error {
	file, err := key.Path()
	if err != nil {
		return err
	}
	err = key.Create()
	if errors.Is(err, os.ErrExist) {
		fmt.Fprintf(out, "you already have a key in %s\n", file)
		return nil
	}

	if err != nil {
		return err
	}

	fmt.Fprintf(out, "made a key in %s\n", file)
	return nil

}
