package httpapi

import (
	"net/http"

	"task161-emergencycast/internal/model"
)

// handleCreateTerminal registers a terminal.
func (s *Server) handleCreateTerminal(w http.ResponseWriter, r *http.Request) {
	var req model.Terminal
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body", "BAD_BODY")
		return
	}
	created, err := s.app.Terminal.CreateTerminal(r.Context(), &req)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// handleListTerminals lists terminals, optionally filtered by ?region=.
func (s *Server) handleListTerminals(w http.ResponseWriter, r *http.Request) {
	regionID, err := parseInt64(r.URL.Query().Get("region"))
	if err != nil {
		regionID = 0
	}
	if regionID > 0 {
		terms, err := s.app.Terminal.ListByRegion(r.Context(), regionID)
		if err != nil {
			respondError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, terms)
		return
	}
	terms, err := s.app.Terminal.List(r.Context())
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, terms)
}

// handleGetTerminal returns one terminal.
func (s *Server) handleGetTerminal(w http.ResponseWriter, r *http.Request) {
	id, ok := mustID(w, r)
	if !ok {
		return
	}
	t, err := s.app.Terminal.Get(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// handleUpdateTerminal updates a terminal.
func (s *Server) handleUpdateTerminal(w http.ResponseWriter, r *http.Request) {
	id, ok := mustID(w, r)
	if !ok {
		return
	}
	var req model.Terminal
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body", "BAD_BODY")
		return
	}
	req.ID = id
	if err := s.app.Terminal.UpdateTerminal(r.Context(), &req); err != nil {
		respondError(w, err)
		return
	}
	t, err := s.app.Terminal.Get(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}
