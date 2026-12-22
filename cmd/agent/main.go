package main 

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/Yengner/mini-apollo/internal/agent"
	"github.com/Yengner/mini-apollo/internal/docker"
	"github.com/Yengner/mini-apollo/internal/health"

)

func main() {
	service := flag.String("service", "web", "service name")
	from := flag.String("from", "", "image running now; empty for a first deploy")
	to := flag.String("to", "", "image to deploy")
	port := flag.String("port", "8080:80", "host:container port")
	healthURL := flag.String("health", "http://localhost:8080", "health check URL")
	timeout := flag.Duration("timeout", 30*time.Second, "how long to wait for healthy")
	flag.Parse()

	if *to == "" {
		fmt.Fprintln(os.Stderr, "-to is required")
		os.Exit(2)
	}

	// Ctrl+C cancels the context, which will interrupt the health check. Rollback still gets its own 30 seconds
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	rt := &docker.Runtime{Ports: map[string]string{*service: *port}}
	hc := health.New(map[string]string{*service: *healthURL})

	res := agent.ApplyPlan(ctx, rt, hc, *service, *from, *to, *timeout)
	fmt.Printf("%s: %s\n", res.Status, res.Reason)
	if res.Status != agent.Succeeded {
		os.Exit(1)
	}
}