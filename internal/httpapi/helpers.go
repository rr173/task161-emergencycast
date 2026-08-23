package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"task161-emergencycast/internal/model"
)

func parseInt64(s string) (int64, error) { return strconv.ParseInt(s, 10, 64) }

// decodeBody reads and decodes a JSON request body, limiting its size.
func decodeBody(r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

// respondError maps a service/model error to an HTTP status.
func respondError(w http.ResponseWriter, err error) {
	var appErr *model.Error
	if errors.As(err, &appErr) {
		switch {
		case model.IsNotFound(appErr):
			writeError(w, http.StatusNotFound, appErr.Error(), appErr.Code)
		case model.IsConflict(appErr):
			writeError(w, http.StatusConflict, appErr.Error(), appErr.Code)
		case model.IsDuplicate(appErr):
			writeError(w, http.StatusConflict, appErr.Error(), appErr.Code)
		case model.IsInvalid(appErr):
			writeError(w, http.StatusBadRequest, appErr.Error(), appErr.Code)
		case model.IsSealed(appErr):
			writeError(w, http.StatusLocked, appErr.Error(), appErr.Code)
		case errors.Is(appErr, model.ErrForbiddenState):
			writeError(w, http.StatusConflict, appErr.Error(), appErr.Code)
		default:
			writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		}
		return
	}
	writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
}

// handleHealth reports liveness.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleSelfCheck runs a lightweight database probe without mutating state.
func (s *Server) handleSelfCheck(w http.ResponseWriter, r *http.Request) {
	counts, err := s.app.Recover(r.Context())
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "counts": counts})
}

// mustID extracts the {id} path value or writes a 400.
func mustID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := parseInt64(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id", "BAD_ID")
		return 0, false
	}
	return id, true
}

// background returns a context bound to the request lifetime.
func background(r *http.Request) context.Context { return r.Context() }
