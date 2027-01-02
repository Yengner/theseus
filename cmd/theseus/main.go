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
	args, despite, err := takeReason(args, "--despite")
	if err != nil {
		return err
	}
	args, unchecked, err := takeReason(args, "--unchecked")
	if err != nil {
		return err
	}
	args = addService(ctx, args)

	switch {
	case len(args) == 0, len(args) == 1 && args[0] == "help":
		fmt.Fprintln(out, help)
		return nil
	case len(args) == 1 && args[0] == "start":
		return start(ctx, out, client)

	case len(args) == 2 && args[0] == "ship":
		if keyErr != nil {
			return keyErr
		}
		return shipCommit(ctx, out, client, args[1], despite, unchecked)
	case len(args) == 1 && args[0] == "build":
		_, err := buildImage(ctx, out, os.Stderr, "HEAD")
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
	case len(args) == 1 && args[0] == "lane":
		return printLane(ctx, out, "origin/main")
	case len(args) == 2 && args[0] == "lane":
		return printLane(ctx, out, args[1])
	case len(args) == 2 && args[0] == "visit":
		return visitFeatures(ctx, out, args[1])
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
		return fmt.Errorf("don't understand %q. Try: theseus help", strings.Join(args, " "))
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
