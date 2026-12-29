package main

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestMoveKeepsInFlightRequest(t *testing.T) {
	started := make(chan struct{})
	finish := make(chan struct{})
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-finish
		io.WriteString(w, "first")
	}))
	defer first.Close()

	app := newVersion("new")
	app.move(first.Listener.Addr().(*net.TCPAddr).Port)
	nextPort := fakeApp(t, map[string]string{"/login": "second"})

	request := func() string {
		reply := httptest.NewRecorder()
		app.handler.ServeHTTP(reply, httptest.NewRequest("GET", "/login", nil))
		return reply.Body.String()
	}
	result := make(chan string, 1)
	go func() { result <- request() }()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		close(finish)
		t.Fatal("first request never arrived")
	}
	app.move(nextPort)
	close(finish)
	if got := <-result; got != "first" {
		t.Errorf("in-flight request got %q", got)
	}
	if got := request(); got != "second" {
		t.Errorf("next request got %q", got)
	}
}
