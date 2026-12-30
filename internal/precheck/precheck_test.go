// Package precheck tries a new copy's pages before any visitor can reach them.
package precheck

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

const visits = 3 // a page that only fails sometimes is broken too

// Answer is what one page did.
type Answer struct {
	Status int // 0 means it didn't answer
}

var client = &http.Client{
	Timeout: 10 * time.Second,
	// Don't follow a redirect to the login page, or that page would pass for this one.
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// Visit loads a page a few times and returns the first bad answer, or the last good one.
func Visit(ctx context.Context, port int, address string) Answer {
	var a Answer
	for range visits {
		if a = load(ctx, port, address); !a.OK() {
			return a
		}
	}
	return a
}

func load(ctx context.Context, port int, address string) Answer {
	url := fmt.Sprintf("http://127.0.0.1:%d%s", port, address)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Answer{}
	}
	resp, err := client.Do(req)
	if err != nil {
		return Answer{}
	}
	resp.Body.Close()
	return Answer{Status: resp.StatusCode}
}

// OK reports whether the page works. Asking for a login is working.
func (a Answer) OK() bool {
	return a.Status >= 200 && a.Status < 400 || a.NeedsLogin()
}

// NeedsLogin means nobody saw the page itself, so this proves very little.
func (a Answer) NeedsLogin() bool {
	return a.Status == http.StatusUnauthorized || a.Status == http.StatusForbidden ||
		a.Status >= 300 && a.Status < 400
}

// Broke reports whether the new copy broke a page that works for people today.
// If it fails the same way today, the cause may be somewhere else, like an API that's down.
func Broke(next, today Answer) bool {
	return !next.OK() && next.kind() != today.kind()
}

func (a Answer) kind() string {
	switch {
	case a.OK():
		return "works"
	case a.Status == 0 || a.Status >= 500:
		return "crashes"
	}
	return "missing"
}

func (a Answer) String() string {
	if a.Status == 0 {
		return "no answer"
	}
	return fmt.Sprint(a.Status)
}
