package hub

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/Yengner/theseus/internal/api"
)

func (h *Hub) handlePins(w http.ResponseWriter, r *http.Request) {
	features, err := h.Pins(r.PathValue("service"))
	if err != nil {
		serverError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(api.PinList{Features: features}); err != nil {
		log.Printf("write pins: %v", err)
	}
}

func (h *Hub) handleChangePin(w http.ResponseWriter, r *http.Request) {
	var in api.PinChange
	if !readJSON(w, r, &in) {
		return
	}
	if in.Feature == "" || strings.Contains(in.Feature, "/") {
		http.Error(w, "feature must be a name like reports", http.StatusBadRequest)
		return
	}
	if in.Reason == "" {
		http.Error(w, "reason is required", http.StatusBadRequest)
		return
	}

	service := r.PathValue("service")
	change := h.Unpin // always allowed, so you can clean up a feature that's gone
	if in.Pinned {
		if !h.knowsFeature(w, service, in.Feature) {
			return
		}
		change = h.Pin
	}
	if err := change(service, in.Feature, in.Reason); err != nil {
		serverError(w, err)
		return
	}
	log.Printf("%s: %s pinned=%v: %s", service, in.Feature, in.Pinned, in.Reason)
	w.WriteHeader(http.StatusNoContent)
}
