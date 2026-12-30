package main

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/Yengner/theseus/internal/api"
)

const keepOutput = 100_000 // bytes per step; the end matters most, because errors come last

// recorder saves a ship while it happens. If saving fails, the ship goes on.
type recorder struct {
	client  *api.Client
	service string
	out     io.Writer
	secrets []string // never saved

	mu      sync.Mutex
	run     api.Run
	changed bool
	saved   time.Time // the hub thinks we died if this gets too old

	stop chan struct{} // closed when there's nothing left to save
	done chan struct{} // closed when the saver is finished
}

func newRecorder(client *api.Client, out io.Writer, service, commit, title string, settings map[string]string) *recorder {
	now := time.Now().UTC()
	r := &recorder{
		client: client, service: service, out: out, secrets: secretsIn(settings),
		run: api.Run{
			ID: now.Format("20060102-150405.000") + "-" + commit, Commit: commit, Title: title,
			Status: api.RunRunning, Started: now, Steps: []api.Step{},
		},
		changed: true,
		stop:    make(chan struct{}),
		done:    make(chan struct{}),
	}
	go r.saveOften()
	return r
}

// step runs one station, and records its output and how it ended.
func (r *recorder) step(name string, do func(out io.Writer) error) error {
	r.mu.Lock()
	r.run.Steps = append(r.run.Steps, api.Step{Name: name, Status: api.RunRunning, Started: time.Now().UTC()})
	r.changed = true
	r.mu.Unlock()

	err := do(io.MultiWriter(r.out, r))
	if err != nil {
		fmt.Fprintln(r, err) // the terminal shows it at the end
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	s := &r.run.Steps[len(r.run.Steps)-1]
	s.Finished, s.Status = time.Now().UTC(), api.RunPassed
	if err != nil {
		s.Status = api.RunFailed
	}
	r.changed = true
	return err
}

// Write adds output to the current step.
func (r *recorder) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := &r.run.Steps[len(r.run.Steps)-1]
	s.Output += string(p)
	if extra := len(s.Output) - 2*keepOutput; extra > 0 {
		s.Output = s.Output[extra+keepOutput:] // cut half at once, not a little every time
	}
	r.changed = true
	return len(p), nil
}

// finish saves how the run ended.
func (r *recorder) finish(status string) {
	close(r.stop)
	<-r.done

	r.mu.Lock()
	r.run.Status, r.run.Finished = status, time.Now().UTC()
	r.changed = true
	r.mu.Unlock()

	var err error
	for range 3 {
		if err = r.save(); err == nil {
			return
		}
		time.Sleep(time.Second)
	}
	fmt.Fprintln(r.out, "warning: this run isn't on the runs page:", err)
}

// saveOften lets the runs page follow along.
func (r *recorder) saveOften() {
	defer close(r.done)
	for {
		r.save() // finish reports it if the hub stays down
		select {
		case <-r.stop:
			return
		case <-time.After(time.Second):
		}
	}
}

func (r *recorder) save() error {
	r.mu.Lock()
	if !r.changed && time.Since(r.saved) < 5*time.Second {
		r.mu.Unlock()
		return nil
	}
	run := r.run
	run.Steps = make([]api.Step, len(r.run.Steps))
	for i, s := range r.run.Steps {
		s.Output = hide(s.Output, r.secrets)
		if len(s.Output) > keepOutput {
			s.Output = "(the start was cut)\n" + s.Output[len(s.Output)-keepOutput:]
		}
		run.Steps[i] = s
	}
	r.changed, r.saved = false, time.Now()
	r.mu.Unlock() // don't hold it while talking to the hub, or the ship would wait

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	err := r.client.SaveRun(ctx, r.service, run)
	if err != nil {
		r.mu.Lock()
		r.changed = true
		r.mu.Unlock()
	}
	return err
}

// secretsIn lists what must not be saved: every setting, and the password inside a database address.
func secretsIn(settings map[string]string) []string {
	var secrets []string
	for _, value := range settings {
		if len(value) >= 6 { // hiding "3000" everywhere would ruin the output
			secrets = append(secrets, value)
		}
		if u, err := url.Parse(value); err == nil && u.User != nil {
			if password, ok := u.User.Password(); ok && password != "" {
				secrets = append(secrets, password)
			}
		}
	}
	return secrets
}

func hide(text string, secrets []string) string {
	for _, s := range secrets {
		text = strings.ReplaceAll(text, s, "[hidden]")
	}
	return text
}
