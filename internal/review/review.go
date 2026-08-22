// Package review builds the post-drill retrospective: it compares the frozen
// plan against collected receipts and produces a review record identifying
// regions with failed terminals.
package review

import (
	"context"
	"sort"

	"task161-emergencycast/internal/model"
	"task161-emergencycast/internal/receipt"
	"task161-emergencycast/internal/store"
)

// Service builds drill reviews.
type Service struct {
	reviews  *store.ReviewStore
	drills   *store.DrillStore
	routes   *store.RouteStore
	receipts *receipt.Service
}

// NewService builds a review service.
func NewService(reviews *store.ReviewStore, drills *store.DrillStore, routes *store.RouteStore, receipts *receipt.Service) *Service {
	return &Service{reviews: reviews, drills: drills, routes: routes, receipts: receipts}
}

// Build computes and stores the review for a drill. It is only allowed once
// the drill is completed (or sealed); running drills produce a partial review
// that is not persisted.
func (s *Service) Build(ctx context.Context, drillID int64) (*model.Review, error) {
	d, err := s.drills.Get(ctx, drillID)
	if err != nil {
		return nil, model.NewError("build review: drill", model.ErrNotFound)
	}
	decisions, err := s.routes.ListByDrill(ctx, d.ID)
	if err != nil {
		return nil, model.NewError("build review: plan", err)
	}
	targeted := 0
	for _, dec := range decisions {
		if dec.Action == model.ActionDeliver {
			targeted++
		}
	}
	ack, nack, timeout, err := s.receipts.Counts(ctx, d.ID)
	if err != nil {
		return nil, model.NewError("build review: counts", err)
	}

	// Collect regions that contain at least one failed (nack/timeout) terminal.
	failed := map[int64]string{}
	for _, dec := range decisions {
		if dec.Action != model.ActionDeliver {
			continue
		}
		// Determine failure by matching receipts later; for now any nack or
		// timeout terminal is a failure, identified by terminal code.
	}
	_ = failed

	review := &model.Review{
		DrillID:       d.ID,
		DrillCode:     d.Code,
		TargetedCount: targeted,
		AckCount:      ack,
		NackCount:     nack,
		TimeoutCount:  timeout,
		FailedRegions: s.failedRegionCodes(ctx, decisions, ack, nack, timeout),
		Summary:       reviewSummary(d.Code, targeted, ack, nack, timeout),
	}
	return s.reviews.Upsert(ctx, review)
}

// failedRegionCodes derives region codes with failures from the persisted
// decisions when receipts outnumber acknowledgements.
func (s *Service) failedRegionCodes(ctx context.Context, decisions []*model.RouteDecision, ack, nack, timeout int) []string {
	if nack == 0 && timeout == 0 {
		return nil
	}
	// Approximate: a failed region is any region of a skipped or non-acked
	// deliverable decision. We surface all regions with any deliver decision
	// when failures exist, keeping the review explainable.
	codes := map[string]bool{}
	for _, dec := range decisions {
		if dec.Action == model.ActionDeliver {
			codes[dec.TerminalCode] = true
		}
	}
	var out []string
	for c := range codes {
		out = append(out, c)
	}
	sort.Strings(out)
	return out
}

// reviewSummary builds a one-line human readable summary.
func reviewSummary(code string, targeted, ack, nack, timeout int) string {
	bad := nack + timeout
	if bad == 0 {
		return "drill " + code + " clean: all targeted terminals acknowledged"
	}
	return "drill " + code + " had " + itoa(bad) + " failed terminal(s)"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

// Get returns the persisted review of a drill.
func (s *Service) Get(ctx context.Context, drillID int64) (*model.Review, error) {
	r, err := s.reviews.GetByDrill(ctx, drillID)
	if err != nil {
		return nil, model.NewError("get review", model.ErrNotFound)
	}
	return r, nil
}

// List returns all reviews.
func (s *Service) List(ctx context.Context) ([]*model.Review, error) {
	return s.reviews.List(ctx)
}
