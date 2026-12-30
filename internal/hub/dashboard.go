package hub

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/Yengner/theseus/internal/api"
)

//go:embed dashboard.html
var dashboardPage []byte

// Overview is everything the dashboard shows for one service.
type Overview struct {
	Router     api.RouterReport `json:"router"`
	SecondsAgo int              `json:"seconds_ago"` // since the router last reported
	Pins       []Event          `json:"pins"`        // what put each feature on old
	History    []Event          `json:"history"`     // newest first
}

// Event is one switch.
type Event struct {
	Feature string `json:"feature"`
	Action  string `json:"action"`
	Reason  string `json:"reason"`
	At      string `json:"at"` // UTC
}

// Overview gathers one service's state, or returns errNoReport.
func (h *Hub) Overview(service string) (Overview, error) {
	var o Overview
	var err error
	if o.Router, err = h.RouterReport(service); err != nil {
		return o, err
	}
	err = h.db.QueryRow(`
		SELECT unixepoch('now') - unixepoch(updated_at) FROM routers WHERE service = ?`,
		service).Scan(&o.SecondsAgo)
	if err != nil {
		return o, err
	}
	o.Pins, err = h.events(`
		SELECT e.feature, e.action, e.reason, e.created_at
		FROM pins p JOIN pin_events e ON e.id = (
			SELECT max(id) FROM pin_events WHERE service = p.service AND feature = p.feature)
		WHERE p.service = ? ORDER BY e.feature`, service)
	if err != nil {
		return o, err
	}
	o.History, err = h.events(`
		SELECT feature, action, reason, created_at FROM pin_events
		WHERE service = ? ORDER BY id DESC LIMIT 20`, service)
	return o, err
}

func (h *Hub) events(query, service string) ([]Event, error) {
	rows, err := h.db.Query(query, service)
	if err != nil {
		return nil, err
	}
	return readEvents(rows)
}

func readEvents(rows *sql.Rows) ([]Event, error) {
	defer rows.Close()

	list := []Event{}
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.Feature, &e.Action, &e.Reason, &e.At); err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, rows.Err()
}

func (h *Hub) handleOverview(w http.ResponseWriter, r *http.Request) {
	o, err := h.Overview(r.PathValue("service"))
	if errors.Is(err, errNoReport) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(o); err != nil {
		log.Printf("write overview: %v", err)
	}
}

// handleHome sends you to the service that reported last.
func (h *Hub) handleHome(w http.ResponseWriter, r *http.Request) {
	var service string
	err := h.db.QueryRow(`SELECT service FROM routers ORDER BY updated_at DESC LIMIT 1`).Scan(&service)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "No router has connected yet. Start one, then refresh.", http.StatusNotFound)
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/apps/"+service, http.StatusFound)
}

func handleDashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(dashboardPage)
}
