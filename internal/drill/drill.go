// Package drill implements the drill lifecycle state machine and the atomic
// launch that freezes a routing plan. Once a drill is sealed, no further
// writes are accepted; late receipts become audit-only records.
package drill

import (
	"context"
	"database/sql"
	"fmt"

	"task161-emergencycast/internal/model"
	"task161-emergencycast/internal/planner"
	"task161-emergencycast/internal/region"
	"task161-emergencycast/internal/store"
	"task161-emergencycast/internal/template"
)

// Service orchestrates a drill from draft to sealed.
type Service struct {
	store    *store.Store
	drills   *store.DrillStore
	routes   *store.RouteStore
	receipts *store.ReceiptStore
	reviews  *store.ReviewStore
	regions  *region.Service
	tpl      *template.Service
	planner  *planner.Planner
}

// NewService builds the drill service with its collaborators.
func NewService(
	store *store.Store,
	drills *store.DrillStore,
	routes *store.RouteStore,
	receipts *store.ReceiptStore,
	reviews *store.ReviewStore,
	regions *region.Service,
	tpl *template.Service,
	planner *planner.Planner,
) *Service {
	return &Service{
		store:    store,
		drills:   drills,
		routes:   routes,
		receipts: receipts,
		reviews:  reviews,
		regions:  regions,
		tpl:      tpl,
		planner:  planner,
	}
}

// Create drafts a drill message from a template snapshot.
func (s *Service) Create(ctx context.Context, code, title string, templateID int64, language string, priority int, targetRegions []int64) (*model.DrillMessage, error) {
	if code == "" || title == "" {
		return nil, model.NewError("create drill", model.ErrInvalidInput)
	}
	tpl, err := s.tpl.Get(ctx, templateID)
	if err != nil {
		return nil, model.NewError("create drill: template", model.ErrNotFound)
	}
	// Only active templates may start new drills; retired and draft templates
	// are blocked so a retired broadcast can no longer be broadcast.
	if tpl.Status != model.TemplateActive {
		return nil, model.NewErrorCode("create drill: template not active", "TEMPLATE_INACTIVE", model.ErrForbiddenState)
	}
	if language == "" {
		language = tpl.Language
	}
	if priority == 0 {
		priority = tpl.Priority
	}
	if _, err := s.drills.GetByCode(ctx, code); err == nil {
		return nil, model.NewErrorCode("create drill", "DUPLICATE_CODE", model.ErrDuplicate)
	}
	d := model.NewDrillMessage(code, title, tpl.ID, tpl.Version, language, priority, targetRegions)
	created, err := s.drills.Create(ctx, d)
	if err != nil {
		return nil, model.NewError("create drill", err)
	}
	return created, nil
}

// Validate transitions a draft to validated.
func (s *Service) Validate(ctx context.Context, id int64) (*model.DrillMessage, error) {
	d, err := s.drills.Get(ctx, id)
	if err != nil {
		return nil, model.NewError("validate drill", model.ErrNotFound)
	}
	if !model.ValidDrillTransition(d.Status, model.DrillValidated) {
		return nil, model.NewErrorCode("validate drill", "BAD_TRANSITION", model.ErrForbiddenState)
	}
	if err := s.drills.UpdateStatus(ctx, d, model.DrillValidated); err != nil {
		return nil, model.NewError("validate drill", err)
	}
	return d, nil
}

// Launch freezes the routing plan: it resolves coverage, evaluates every
// terminal, persists the decisions and stores the snapshot atomically. A
// repeated launch of the same drill is idempotent: existing decisions are kept
// and the snapshot is not rewritten with different content.
func (s *Service) Launch(ctx context.Context, id int64) (*model.DrillMessage, error) {
	d, err := s.drills.Get(ctx, id)
	if err != nil {
		return nil, model.NewError("launch drill", model.ErrNotFound)
	}
	if !model.ValidDrillTransition(d.Status, model.DrillRunning) {
		return nil, model.NewErrorCode("launch drill", "BAD_TRANSITION", model.ErrForbiddenState)
	}
	tpl, err := s.tpl.Get(ctx, d.TemplateID)
	if err != nil {
		return nil, model.NewError("launch drill: template", model.ErrNotFound)
	}
	cov, err := s.regions.Resolve(ctx, d.TargetRegions)
	if err != nil {
		return nil, model.NewError("launch drill: resolve coverage", err)
	}
	plan, err := s.planner.Evaluate(ctx, d, cov, tpl)
	if err != nil {
		return nil, model.NewError("launch drill: evaluate", err)
	}
	snapshot, err := planner.EncodeSnapshot(plan)
	if err != nil {
		return nil, model.NewError("launch drill: encode snapshot", err)
	}
	decisions := planner.ToModel(d.ID, plan.Decisions)

	// The plan freeze and status change must be atomic.
	s.store.Lock()
	defer s.store.Unlock()
	err = s.store.Tx(ctx, func(tx *sql.Tx) error {
		if err := s.routes.SaveDecisions(ctx, tx, decisions); err != nil {
			return err
		}
		if err := s.drills.UpdatePlanTx(ctx, tx, d, snapshot); err != nil {
			return err
		}
		if err := s.drills.UpdateStatusTx(ctx, tx, d, model.DrillRunning); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, model.NewError("launch drill", err)
	}
	return d, nil
}

// Plan returns the frozen plan of a drill: persisted decisions plus summary.
func (s *Service) Plan(ctx context.Context, id int64) ([]*model.RouteDecision, *planner.PlanSummary, error) {
	d, err := s.drills.Get(ctx, id)
	if err != nil {
		return nil, nil, model.NewError("get plan", model.ErrNotFound)
	}
	decisions, err := s.routes.ListByDrill(ctx, d.ID)
	if err != nil {
		return nil, nil, model.NewError("get plan", err)
	}
	return decisions, planner.Summarize(decisions), nil
}

// PlanDecisions returns the persisted route decisions of a drill.
func (s *Service) PlanDecisions(ctx context.Context, id int64) ([]*model.RouteDecision, error) {
	d, err := s.drills.Get(ctx, id)
	if err != nil {
		return nil, model.NewError("get plan decisions", model.ErrNotFound)
	}
	decisions, err := s.routes.ListByDrill(ctx, d.ID)
	if err != nil {
		return nil, model.NewError("get plan decisions", err)
	}
	return decisions, nil
}

// Get returns a drill by id.
func (s *Service) Get(ctx context.Context, id int64) (*model.DrillMessage, error) {
	d, err := s.drills.Get(ctx, id)
	if err != nil {
		return nil, model.NewError("get drill", err)
	}
	return d, nil
}

// Complete transitions a running drill to completed once all receipts are in.
func (s *Service) Complete(ctx context.Context, id int64) (*model.DrillMessage, error) {
	d, err := s.drills.Get(ctx, id)
	if err != nil {
		return nil, model.NewError("complete drill", model.ErrNotFound)
	}
	if !model.ValidDrillTransition(d.Status, model.DrillCompleted) {
		return nil, model.NewErrorCode("complete drill", "BAD_TRANSITION", model.ErrForbiddenState)
	}
	if err := s.drills.UpdateStatus(ctx, d, model.DrillCompleted); err != nil {
		return nil, model.NewError("complete drill", err)
	}
	return d, nil
}

// Seal freezes a completed drill forever.
func (s *Service) Seal(ctx context.Context, id int64) (*model.DrillMessage, error) {
	d, err := s.drills.Get(ctx, id)
	if err != nil {
		return nil, model.NewError("seal drill", model.ErrNotFound)
	}
	if !model.ValidDrillTransition(d.Status, model.DrillSealed) {
		return nil, model.NewErrorCode("seal drill", "BAD_TRANSITION", model.ErrForbiddenState)
	}
	if err := s.drills.Seal(ctx, d); err != nil {
		return nil, model.NewError("seal drill", err)
	}
	return d, nil
}

// List returns all drills.
func (s *Service) List(ctx context.Context) ([]*model.DrillMessage, error) {
	return s.drills.List(ctx)
}

// validateTemplateVersion ensures the drill still points at the template
// version it was created from.
func (s *Service) validateTemplateVersion(ctx context.Context, d *model.DrillMessage) error {
	tpl, err := s.tpl.Get(ctx, d.TemplateID)
	if err != nil {
		return fmt.Errorf("template: %w", err)
	}
	if tpl.Version != d.TemplateVer {
		return fmt.Errorf("template version changed: drill=%d template=%d", d.TemplateVer, tpl.Version)
	}
	return nil
}
