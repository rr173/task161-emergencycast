package httpapi

import (
	"net/http"
)

// receiptWriteReq is the request body for writing a delivery receipt.
type receiptWriteReq struct {
	TerminalID int64  `json:"terminal_id"`
	Outcome    string `json:"outcome"` // ack | nack | timeout
	ErrorCode  string `json:"error_code"`
	Message    string `json:"message"`
}

// handleWriteReceipt records a receipt for a drill/terminal pair. It is
// idempotent: retrying the same pair returns the existing receipt.
func (s *Server) handleWriteReceipt(w http.ResponseWriter, r *http.Request) {
	id, ok := mustID(w, r)
	if !ok {
		return
	}
	var req receiptWriteReq
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body", "BAD_BODY")
		return
	}
	rec, err := s.app.Receipt.Write(r.Context(), id, req.TerminalID, req.Outcome, req.ErrorCode, req.Message)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, rec)
}

// handleListReceipts returns all receipts of a drill.
func (s *Server) handleListReceipts(w http.ResponseWriter, r *http.Request) {
	id, ok := mustID(w, r)
	if !ok {
		return
	}
	receipts, err := s.app.Receipt.List(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, receipts)
}
