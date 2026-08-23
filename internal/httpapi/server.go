// Package httpapi exposes the emergency broadcast routing drill service over
// JSON HTTP. All routes are prefixed with /api; health and self-check live at
// /api/healthz and /api/self-check. Every handler returns stable JSON errors.
package httpapi

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"task161-emergencycast/internal/service"
)

// Server hosts the HTTP handler.
type Server struct {
	app *service.App
	mux *http.ServeMux
}

// New builds the HTTP server wiring every route to the application.
func New(app *service.App) *Server {
	s := &Server{app: app, mux: http.NewServeMux()}
	s.routes()
	return s
}

// Handler returns the root http.Handler with middleware applied.
func (s *Server) Handler() http.Handler {
	return s.withLogging(s.mux)
}

// routes registers every endpoint.
func (s *Server) routes() {
	// Regions
	s.mux.HandleFunc("POST /api/regions", s.handleCreateRegion)
	s.mux.HandleFunc("GET /api/regions", s.handleListRegions)
	s.mux.HandleFunc("GET /api/regions/{id}", s.handleGetRegion)
	s.mux.HandleFunc("GET /api/regions/{id}/descendants", s.handleRegionDescendants)

	// Terminals
	s.mux.HandleFunc("POST /api/terminals", s.handleCreateTerminal)
	s.mux.HandleFunc("GET /api/terminals", s.handleListTerminals)
	s.mux.HandleFunc("GET /api/terminals/{id}", s.handleGetTerminal)
	s.mux.HandleFunc("PUT /api/terminals/{id}", s.handleUpdateTerminal)

	// Templates
	s.mux.HandleFunc("POST /api/templates", s.handleCreateTemplate)
	s.mux.HandleFunc("GET /api/templates", s.handleListTemplates)
	s.mux.HandleFunc("GET /api/templates/{id}", s.handleGetTemplate)
	s.mux.HandleFunc("POST /api/templates/{id}/activate", s.handleActivateTemplate)
	s.mux.HandleFunc("POST /api/templates/{id}/retire", s.handleRetireTemplate)

	// Drills
	s.mux.HandleFunc("POST /api/drills", s.handleCreateDrill)
	s.mux.HandleFunc("GET /api/drills", s.handleListDrills)
	s.mux.HandleFunc("GET /api/drills/{id}", s.handleGetDrill)
	s.mux.HandleFunc("POST /api/drills/{id}/validate", s.handleValidateDrill)
	s.mux.HandleFunc("POST /api/drills/{id}/launch", s.handleLaunchDrill)
	s.mux.HandleFunc("POST /api/drills/{id}/complete", s.handleCompleteDrill)
	s.mux.HandleFunc("GET /api/drills/{id}/plan", s.handleGetPlan)
	s.mux.HandleFunc("POST /api/drills/{id}/seal", s.handleSealDrill)

	// Receipts
	s.mux.HandleFunc("POST /api/drills/{id}/receipts", s.handleWriteReceipt)
	s.mux.HandleFunc("GET /api/drills/{id}/receipts", s.handleListReceipts)

	// Reviews
	s.mux.HandleFunc("POST /api/drills/{id}/review", s.handleBuildReview)
	s.mux.HandleFunc("GET /api/drills/{id}/review", s.handleGetReview)
	s.mux.HandleFunc("GET /api/reviews", s.handleListReviews)

	// System
	s.mux.HandleFunc("GET /api/healthz", s.handleHealth)
	s.mux.HandleFunc("GET /api/self-check", s.handleSelfCheck)
}

// withLogging adds a minimal request log for observability.
func (s *Server) withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(start))
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// errorBody is the stable error envelope.
type errorBody struct {
	Error string `json:"error"`
	Code  string `json:"code,omitempty"`
}

func writeError(w http.ResponseWriter, status int, msg, code string) {
	writeJSON(w, status, errorBody{Error: msg, Code: code})
}

func pathID(r *http.Request) (int64, bool) {
	id, err := parseInt64(r.PathValue("id"))
	if err != nil {
		return 0, false
	}
	return id, true
}
