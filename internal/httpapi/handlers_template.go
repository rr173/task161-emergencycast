package httpapi

import (
	"net/http"

	"task161-emergencycast/internal/model"
)

// handleCreateTemplate creates a draft broadcast template.
func (s *Server) handleCreateTemplate(w http.ResponseWriter, r *http.Request) {
	var req model.BroadcastTemplate
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body", "BAD_BODY")
		return
	}
	created, err := s.app.Template.CreateTemplate(r.Context(), &req)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// handleListTemplates lists templates, optionally filtered by ?status=.
func (s *Server) handleListTemplates(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	list, err := s.app.Template.List(r.Context(), status)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// handleGetTemplate returns one template.
func (s *Server) handleGetTemplate(w http.ResponseWriter, r *http.Request) {
	id, ok := mustID(w, r)
	if !ok {
		return
	}
	t, err := s.app.Template.Get(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// handleActivateTemplate transitions a template to active.
func (s *Server) handleActivateTemplate(w http.ResponseWriter, r *http.Request) {
	id, ok := mustID(w, r)
	if !ok {
		return
	}
	t, err := s.app.Template.Activate(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// handleRetireTemplate transitions a template to retired.
func (s *Server) handleRetireTemplate(w http.ResponseWriter, r *http.Request) {
	id, ok := mustID(w, r)
	if !ok {
		return
	}
	t, err := s.app.Template.Retire(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}
