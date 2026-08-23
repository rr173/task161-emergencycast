package httpapi

import (
	"net/http"
)

// handleBuildReview computes and persists the review of a drill.
func (s *Server) handleBuildReview(w http.ResponseWriter, r *http.Request) {
	id, ok := mustID(w, r)
	if !ok {
		return
	}
	review, err := s.app.Review.Build(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, review)
}

// handleGetReview returns the persisted review of a drill.
func (s *Server) handleGetReview(w http.ResponseWriter, r *http.Request) {
	id, ok := mustID(w, r)
	if !ok {
		return
	}
	review, err := s.app.Review.Get(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, review)
}

// handleListReviews returns all reviews.
func (s *Server) handleListReviews(w http.ResponseWriter, r *http.Request) {
	reviews, err := s.app.Review.List(r.Context())
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, reviews)
}
