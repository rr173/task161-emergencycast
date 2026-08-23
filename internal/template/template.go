// Package template manages broadcast templates and their lifecycle. Every
// drill references a template snapshot (id + version) so later template edits
// never alter the meaning of an already launched drill.
package template

import (
	"context"

	"task161-emergencycast/internal/model"
	"task161-emergencycast/internal/store"
)

// Service manages broadcast templates.
type Service struct {
	templates *store.TemplateStore
}

// NewService builds a template service.
func NewService(templates *store.TemplateStore) *Service {
	return &Service{templates: templates}
}

// CreateTemplate creates a draft template.
func (s *Service) CreateTemplate(ctx context.Context, t *model.BroadcastTemplate) (*model.BroadcastTemplate, error) {
	if t.Code == "" || t.Name == "" || t.Content == "" {
		return nil, model.NewError("create template", model.ErrInvalidInput)
	}
	if t.Priority < 0 || t.Priority > 100 {
		return nil, model.NewError("create template: priority out of range", model.ErrInvalidInput)
	}
	if _, err := s.templates.GetByCode(ctx, t.Code); err == nil {
		return nil, model.NewErrorCode("create template", "DUPLICATE_CODE", model.ErrDuplicate)
	}
	created, err := s.templates.Create(ctx, t)
	if err != nil {
		return nil, model.NewError("create template", err)
	}
	return created, nil
}

// Activate transitions a draft template to active.
func (s *Service) Activate(ctx context.Context, id int64) (*model.BroadcastTemplate, error) {
	t, err := s.templates.Get(ctx, id)
	if err != nil {
		return nil, model.NewError("activate template", model.ErrNotFound)
	}
	if t.Status != model.TemplateDraft {
		return nil, model.NewErrorCode("activate template", "BAD_STATUS", model.ErrForbiddenState)
	}
	t.Status = model.TemplateActive
	if err := s.templates.Update(ctx, t); err != nil {
		return nil, model.NewError("activate template", err)
	}
	return t, nil
}

// Retire transitions an active template to retired. Active drills keep their
// snapshot; only new drills are blocked.
func (s *Service) Retire(ctx context.Context, id int64) (*model.BroadcastTemplate, error) {
	t, err := s.templates.Get(ctx, id)
	if err != nil {
		return nil, model.NewError("retire template", model.ErrNotFound)
	}
	if t.Status != model.TemplateActive {
		return nil, model.NewErrorCode("retire template", "BAD_STATUS", model.ErrForbiddenState)
	}
	t.Status = model.TemplateRetired
	if err := s.templates.Update(ctx, t); err != nil {
		return nil, model.NewError("retire template", err)
	}
	return t, nil
}

// Get returns a template by id.
func (s *Service) Get(ctx context.Context, id int64) (*model.BroadcastTemplate, error) {
	t, err := s.templates.Get(ctx, id)
	if err != nil {
		return nil, model.NewError("get template", err)
	}
	return t, nil
}

// List returns templates by optional status filter.
func (s *Service) List(ctx context.Context, status string) ([]*model.BroadcastTemplate, error) {
	return s.templates.List(ctx, status)
}
