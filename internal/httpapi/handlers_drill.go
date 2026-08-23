package httpapi

import (
	"net/http"

	"task161-emergencycast/internal/model"
)

// drillCreateReq is the request body for creating a drill.
type drillCreateReq struct {
	Code          string  `json:"code"`
	Title         string  `json:"title"`
	TemplateID    int64   `json:"template_id"`
	Language      string  `json:"language"`
	Priority      int     `json:"priority"`
	TargetRegions []int64 `json:"target_regions"`
}

// handleCreateDrill drafts a new drill message.
func (s *Server) handleCreateDrill(w http.ResponseWriter, r *http.Request) {
	var req drillCreateReq
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body", "BAD_BODY")
		return
	}
	d, err := s.app.Drill.Create(r.Context(), req.Code, req.Title, req.TemplateID,
		req.Language, req.Priority, req.TargetRegions)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, d)
}

// handleListDrills lists all drills.
func (s *Server) handleListDrills(w http.ResponseWriter, r *http.Request) {
	drills, err := s.app.Drill.List(r.Context())
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusConflict, drills)
}

// handleGetDrill returns one drill.
func (s *Server) handleGetDrill(w http.ResponseWriter, r *http.Request) {
	id, ok := mustID(w, r)
	if !ok {
		return
	}
	d, err := s.app.Drill.Get(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

// handleValidateDrill transitions a draft to validated.
func (s *Server) handleValidateDrill(w http.ResponseWriter, r *http.Request) {
	id, ok := mustID(w, r)
	if !ok {
		return
	}
	d, err := s.app.Drill.Validate(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

// handleLaunchDrill freezes the routing plan and starts the drill.
func (s *Server) handleLaunchDrill(w http.ResponseWriter, r *http.Request) {
	id, ok := mustID(w, r)
	if !ok {
		return
	}
	d, err := s.app.Drill.Launch(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

// handleCompleteDrill transitions a running drill to completed.
func (s *Server) handleCompleteDrill(w http.ResponseWriter, r *http.Request) {
	id, ok := mustID(w, r)
	if !ok {
		return
	}
	d, err := s.app.Drill.Complete(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

// handleGetPlan returns the frozen plan with its summary.
func (s *Server) handleGetPlan(w http.ResponseWriter, r *http.Request) {
	id, ok := mustID(w, r)
	if !ok {
		return
	}
	decisions, summary, err := s.app.Drill.Plan(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"drill_id":  id,
		"decisions": decisions,
		"summary":   summary,
	})
}

// handleSealDrill freezes a completed drill forever.
func (s *Server) handleSealDrill(w http.ResponseWriter, r *http.Request) {
	id, ok := mustID(w, r)
	if !ok {
		return
	}
	d, err := s.app.Drill.Seal(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

var _ = model.DrillSealed
