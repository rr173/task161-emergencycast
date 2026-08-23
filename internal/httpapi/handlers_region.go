package httpapi

import (
	"net/http"

	"task161-emergencycast/internal/model"
)

// handleCreateRegion creates a region.
func (s *Server) handleCreateRegion(w http.ResponseWriter, r *http.Request) {
	var req model.Region
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body", "BAD_BODY")
		return
	}
	created, err := s.app.Region.CreateRegion(r.Context(), &req)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// handleListRegions lists all regions.
func (s *Server) handleListRegions(w http.ResponseWriter, r *http.Request) {
	regions, err := s.app.Region.List(r.Context())
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, regions)
}

// handleGetRegion returns one region.
func (s *Server) handleGetRegion(w http.ResponseWriter, r *http.Request) {
	id, ok := mustID(w, r)
	if !ok {
		return
	}
	reg, err := s.app.Region.Get(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, reg)
}

// handleRegionDescendants returns a region and its subtree.
func (s *Server) handleRegionDescendants(w http.ResponseWriter, r *http.Request) {
	id, ok := mustID(w, r)
	if !ok {
		return
	}
	regions, err := s.app.Region.Descendants(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, regions)
}
