// Package receipt handles delivery receipts written back by terminals. The
// (drill_id, terminal_id) uniqueness is the idempotency guard: an operator may
// retry the same drill safely and terminals never get double counted. Receipts
// written against a sealed drill are rejected.
package receipt

import (
	"context"

	"task161-emergencycast/internal/model"
	"task161-emergencycast/internal/store"
	"task161-emergencycast/internal/terminal"
)

// Service writes and queries receipts.
type Service struct {
	receipts *store.ReceiptStore
	drills   *store.DrillStore
	routes   *store.RouteStore
	terms    *terminal.Service
}

// NewService builds a receipt service.
func NewService(receipts *store.ReceiptStore, drills *store.DrillStore, routes *store.RouteStore, terms *terminal.Service) *Service {
	return &Service{receipts: receipts, drills: drills, routes: routes, terms: terms}
}

// Write records a receipt for a drill/terminal pair. Attempts are idempotent:
// a second write for the same pair returns the existing receipt unchanged.
func (s *Service) Write(ctx context.Context, drillID, terminalID int64, outcome, errorCode, message string) (*model.Receipt, error) {
	d, err := s.drills.Get(ctx, drillID)
	if err != nil {
		return nil, model.NewError("write receipt: drill", model.ErrNotFound)
	}
	// A sealed drill is frozen forever; late receipts are rejected so the
	// audit built from the frozen plan and recorded receipts cannot be
	// rewritten after sealing.
	if d.Status == model.DrillSealed {
		return nil, model.NewErrorCode("write receipt: drill sealed", "SEALED", model.ErrSealed)
	}
	t, err := s.terms.Get(ctx, terminalID)
	if err != nil {
		return nil, model.NewError("write receipt: terminal", model.ErrNotFound)
	}
	switch outcome {
	case model.ReceiptAck, model.ReceiptNack, model.ReceiptTimeout:
	default:
		return nil, model.NewError("write receipt: bad outcome", model.ErrInvalidInput)
	}

	// Check the terminal was targeted by this drill before accepting a receipt.
	targeted, err := s.wasTargeted(ctx, drillID, terminalID)
	if err != nil {
		return nil, err
	}
	if !targeted {
		return nil, model.NewErrorCode("write receipt: terminal not targeted", "NOT_TARGETED", model.ErrForbiddenState)
	}

	rec := &model.Receipt{
		DrillID:      drillID,
		TerminalID:   terminalID,
		TerminalCode: t.Code,
		Outcome:      outcome,
		ErrorCode:    errorCode,
		Message:      message,
		Attempt:      1,
	}
	existing, err := s.receipts.Insert(ctx, rec)
	if err != nil {
		return nil, model.NewError("write receipt", err)
	}
	return existing, nil
}

// wasTargeted checks the frozen plan for a deliver decision on the terminal.
// Only terminals with a deliver action in the frozen plan may report a
// receipt; skipped or unknown terminals are rejected.
func (s *Service) wasTargeted(ctx context.Context, drillID, terminalID int64) (bool, error) {
	decisions, err := s.routes.ListByDrill(ctx, drillID)
	if err != nil {
		return false, model.NewError("write receipt: plan lookup", err)
	}
	for _, dec := range decisions {
		if dec.TerminalID == terminalID && dec.Action == model.ActionDeliver {
			return true, nil
		}
	}
	return false, nil
}

// List returns receipts of a drill.
func (s *Service) List(ctx context.Context, drillID int64) ([]*model.Receipt, error) {
	if _, err := s.drills.Get(ctx, drillID); err != nil {
		return nil, model.NewError("list receipts: drill", model.ErrNotFound)
	}
	return s.receipts.ListByDrill(ctx, drillID)
}

// Counts returns ack/nack/timeout counts for a drill.
func (s *Service) Counts(ctx context.Context, drillID int64) (ack, nack, timeout int, err error) {
	if ack, err = s.receipts.CountByOutcome(ctx, drillID, model.ReceiptAck); err != nil {
		return
	}
	if nack, err = s.receipts.CountByOutcome(ctx, drillID, model.ReceiptNack); err != nil {
		return
	}
	if timeout, err = s.receipts.CountByOutcome(ctx, drillID, model.ReceiptTimeout); err != nil {
		return
	}
	return
}
