package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Yengner/theseus/internal/agent"
	"github.com/Yengner/theseus/internal/api"
	"github.com/Yengner/theseus/internal/docker"
	"github.com/Yengner/theseus/internal/health"
	"github.com/Yengner/theseus/internal/key"
)

func main() {
	hubURL := flag.String("hub", "http://127.0.0.1:7070", "hub address")
	service := flag.String("service", "web", "service name")
	port := flag.String("port", "8080:80", "host:container port")
	healthURL := flag.String("health", "http://localhost:8080", "health check URL")
	interval := flag.Duration("interval", 10*time.Second, "time between check-ins")
	timeout := flag.Duration("timeout", 30*time.Second, "how long to wait for healthy")
	flag.Parse()

	secret, err := key.Load()
	if err != nil {
		log.Fatal(err)
	}

	// Ctrl+C or a normal kill stops the loop. Rollback still gets time to finish.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	loop := &agent.Loop{
		Hub:      api.NewClient(*hubURL, secret),
		Runtime:  &docker.Runtime{Ports: map[string]string{*service: *port}},
		Health:   health.New(map[string]string{*service: *healthURL}),
		Service:  *service,
		Interval: *interval,
		Timeout:  *timeout,
	}
	log.Printf("agent for %s checking in with %s every %s", *service, *hubURL, *interval)
	loop.Run(ctx)
	log.Print("agent stopped")
}
