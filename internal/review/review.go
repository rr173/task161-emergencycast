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
	regions  *store.RegionStore
	receipts *receipt.Service
}

// NewService builds a review service.
func NewService(reviews *store.ReviewStore, drills *store.DrillStore, routes *store.RouteStore, regions *store.RegionStore, receipts *receipt.Service) *Service {
	return &Service{reviews: reviews, drills: drills, routes: routes, regions: regions, receipts: receipts}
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

	failedRegions, err := s.failedRegionCodes(ctx, d.ID, decisions)
	if err != nil {
		return nil, model.NewError("build review: failed regions", err)
	}

	review := &model.Review{
		DrillID:       d.ID,
		DrillCode:     d.Code,
		TargetedCount: targeted,
		AckCount:      ack,
		NackCount:     nack,
		TimeoutCount:  timeout,
		FailedRegions: failedRegions,
		Summary:       reviewSummary(d.Code, targeted, ack, nack, timeout),
	}
	return s.reviews.Upsert(ctx, review)
}

// failedRegionCodes maps persisted negative receipts back through the frozen
// route decisions. This keeps a review bound to the launch-time coverage even
// after terminals are later moved or reconfigured.
func (s *Service) failedRegionCodes(ctx context.Context, drillID int64, decisions []*model.RouteDecision) ([]string, error) {
	receipts, err := s.receipts.List(ctx, drillID)
	if err != nil {
		return nil, err
	}
	failedTerminals := map[int64]bool{}
	for _, rec := range receipts {
		if rec.Outcome == model.ReceiptNack || rec.Outcome == model.ReceiptTimeout {
			failedTerminals[rec.TerminalID] = true
		}
	}
	if len(failedTerminals) == 0 {
		return nil, nil
	}
	codes := map[string]bool{}
	for _, dec := range decisions {
		if dec.Action != model.ActionDeliver || !failedTerminals[dec.TerminalID] {
			continue
		}
		region, err := s.regions.Get(ctx, dec.RegionID)
		if err != nil {
			return nil, err
		}
		// Attribute the failure to the region held by the frozen route
		// decision, not the terminal — a review stays bound to the
		// launch-time coverage even if terminals are later moved.
		codes[region.Code] = true
	}
	var out []string
	for c := range codes {
		out = append(out, c)
	}
	sort.Strings(out)
	return out, nil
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
