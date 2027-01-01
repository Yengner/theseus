package hub

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"

	"github.com/Yengner/theseus/internal/api"
)

var errNoReport = errors.New("no router has connected for this service yet")

// SaveRouterReport keeps only the newest report for a service.
func (h *Hub) SaveRouterReport(service string, r api.RouterReport) error {
	body, err := json.Marshal(r)
	if err != nil {
		return err
	}
	if r.Minute != nil {
		if err := h.saveMinute(service, *r.Minute); err != nil {
			return err
		}
	}
	_, err = h.db.Exec(`
		INSERT INTO routers (service, body) VALUES (?, ?)
		ON CONFLICT (service) DO UPDATE SET body = excluded.body, updated_at = CURRENT_TIMESTAMP`,
		service, string(body))
	return err
}

// RouterReport returns the newest report, or errNoReport.
func (h *Hub) RouterReport(service string) (api.RouterReport, error) {
	var r api.RouterReport
	var body string
	err := h.db.QueryRow(`SELECT body FROM routers WHERE service = ?`, service).Scan(&body)
	if errors.Is(err, sql.ErrNoRows) {
		return r, errNoReport
	}
	if err != nil {
		return r, err
	}
	return r, json.Unmarshal([]byte(body), &r)
}

func (h *Hub) handleSaveRouter(w http.ResponseWriter, r *http.Request) {
	var in api.RouterReport
	if !readJSON(w, r, &in) {
		return
	}
	if err := h.SaveRouterReport(r.PathValue("service"), in); err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Hub) handleRouter(w http.ResponseWriter, r *http.Request) {
	report, err := h.RouterReport(r.PathValue("service"))
	if errors.Is(err, errNoReport) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(report); err != nil {
		log.Printf("write report: %v", err)
	}
}

// knowsFeature answers the request itself and returns false when the app has
// no such feature, so a typo can't look like a rollback.
func (h *Hub) knowsFeature(w http.ResponseWriter, service, feature string) bool {
	report, err := h.RouterReport(service)
	switch {
	case errors.Is(err, errNoReport):
		http.Error(w, err.Error(), http.StatusConflict)
		return false
	case err != nil:
		serverError(w, err)
		return false
	}
	if slices.ContainsFunc(report.Features, func(f api.FeatureReport) bool { return f.Name == feature }) {
		return true
	}
	http.Error(w, fmt.Sprintf("%s has no feature called %s", service, feature), http.StatusNotFound)
	return false
}
