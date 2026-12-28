package hub

import (
	"encoding/json"
	"log"
	"net/http"
	"path"
	"strings"

	"github.com/Yengner/mini-apollo/internal/api"
)

func (h *Hub) handlePins(w http.ResponseWriter, r *http.Request) {
	paths, err := h.Pins(r.PathValue("service"))
	if err != nil {
		serverError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(api.PinList{Paths: paths}); err != nil {
		log.Printf("write pins: %v", err)
	}
}

func (h *Hub) handleChangePin(w http.ResponseWriter, r *http.Request) {
	var in api.PinChange
	if !readJSON(w, r, &in) {
		return
	}
	// Clean removes extras like a last slash, which would never match a page.
	if !strings.HasPrefix(in.Path, "/") || path.Clean(in.Path) != in.Path {
		http.Error(w, "path must look like /reports", http.StatusBadRequest)
		return
	}
	if in.Reason == "" {
		http.Error(w, "reason is required", http.StatusBadRequest)
		return
	}

	change := h.Unpin
	if in.Pinned {
		change = h.Pin
	}
	service := r.PathValue("service")
	if err := change(service, in.Path, in.Reason); err != nil {
		serverError(w, err)
		return
	}
	log.Printf("%s: %s pinned=%v: %s", service, in.Path, in.Pinned, in.Reason)
	w.WriteHeader(http.StatusNoContent)
}
