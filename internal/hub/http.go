package hub

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/Yengner/theseus/internal/agent"
	"github.com/Yengner/theseus/internal/api"
	"github.com/Yengner/theseus/internal/planner"
)

// Handler exposes the hub over HTTP.
func (h *Hub) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/services/{service}/versions", h.handleVersions)
	mux.HandleFunc("PUT /v1/services/{service}/versions", h.handleSetVersions)

	mux.HandleFunc("PUT /v1/services/{service}/desired", h.handleDesired)
	mux.HandleFunc("POST /v1/services/{service}/heartbeat", h.handleHeartbeat)
	mux.HandleFunc("POST /v1/services/{service}/plans/{id}/result", h.handleResult)
	mux.HandleFunc("GET /v1/services/{service}", h.handleStatus)
	mux.HandleFunc("GET /v1/services/{service}/pins", h.handlePins)
	mux.HandleFunc("PUT /v1/services/{service}/pins", h.handleChangePin)
	mux.HandleFunc("GET /v1/services/{service}/router", h.handleRouter)
	mux.HandleFunc("PUT /v1/services/{service}/router", h.handleSaveRouter)
	mux.HandleFunc("GET /v1/services/{service}/canary", h.handleCanary)
	mux.HandleFunc("PUT /v1/services/{service}/canary", h.handleKeepCanary)
	mux.HandleFunc("DELETE /v1/services/{service}/canary", h.handleEndCanary)
	mux.HandleFunc("GET /v1/ports", h.handlePorts)
	mux.HandleFunc("GET /v1/services/{service}/overview", h.handleOverview)
	mux.HandleFunc("GET /v1/services/{service}/traffic", h.handleTraffic)
	mux.HandleFunc("GET /v1/services/{service}/runs", h.handleRuns)
	mux.HandleFunc("GET /v1/services/{service}/runs/{id}", h.handleRun)
	mux.HandleFunc("PUT /v1/services/{service}/runs/{id}", h.handleSaveRun)
	mux.HandleFunc("GET /v1/services/{service}/changes", h.handleChanges)
	mux.HandleFunc("PUT /v1/services/{service}/changes", h.handleSaveChanges)
	mux.HandleFunc("GET /apps/{service}/runs", handleRunsPage)
	mux.HandleFunc("GET /style.css", handleStyle)
	mux.HandleFunc("GET /apps/{service}", handleDashboard)
	mux.HandleFunc("GET /{$}", h.handleHome)
	return mux
}

func (h *Hub) handleDesired(w http.ResponseWriter, r *http.Request) {
	var in api.Desired
	if !readJSON(w, r, &in) {
		return
	}
	if in.Image == "" {
		http.Error(w, "image is required", http.StatusBadRequest)
		return
	}
	service := r.PathValue("service")
	if err := h.SetDesired(service, in.Image); err != nil {
		serverError(w, err)
		return
	}

	log.Printf("%s: desired is now %s", service, in.Image)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Hub) handleHeartbeat(w http.ResponseWriter, r *http.Request) {
	var in api.Heartbeat
	if !readJSON(w, r, &in) {
		return
	}
	service := r.PathValue("service")

	p, err := h.Heartbeat(service, planner.State{Digest: in.Image, Healthy: in.Healthy})

	if err != nil {
		serverError(w, err)
		return
	}

	var out api.HeartbeatReply
	if p != nil {
		out.Plan = &api.Plan{ID: p.ID, From: p.From, To: p.To}
		log.Printf("%s: sent plan %s, %q to %q", service, p.ID, p.From, p.To)
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(out); err != nil {
		log.Printf("%s: write reply: %v", service, err)
	}
}

func (h *Hub) handleResult(w http.ResponseWriter, r *http.Request) {
	var in api.Result
	if !readJSON(w, r, &in) {
		return
	}

	var status agent.Status
	switch in.Status {
	case api.StatusSucceeded:
		status = agent.Succeeded
	case api.StatusRolledBack:
		status = agent.RolledBack
	case api.StatusFailed:
		status = agent.Failed
	default:
		http.Error(w, "unknown status", http.StatusBadRequest)
		return
	}

	service, id := r.PathValue("service"), r.PathValue("id")
	err := h.Finish(service, id, status, in.Reason)
	if errors.Is(err, ErrPlanNotOpen) {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	log.Printf("%s: plan %s %s: %s", service, id, in.Status, in.Reason)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Hub) handleStatus(w http.ResponseWriter, r *http.Request) {
	st, err := h.Status(r.PathValue("service"))
	if err != nil {
		serverError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(st); err != nil {
		log.Printf("%s: write status: %v", st.Service, err)
	}
}

// readJson decodes the request body into v. On Failure it replies and returns false\
func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return false
	}
	return true
}

// serverError logs the real problem and tells the caller only that one happened.
func serverError(w http.ResponseWriter, err error) {
	log.Printf("error: %v", err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}
