// Package terminal manages receiving terminals and their capability
// declarations. Capabilities drive the language and device-limit checks of the
// routing planner.
package terminal

import (
	"context"
	"fmt"
	"strings"

	"task161-emergencycast/internal/model"
	"task161-emergencycast/internal/store"
)

// Service manages terminals.
type Service struct {
	terms   *store.TerminalStore
	regions *store.RegionStore
}

// NewService builds a terminal service.
func NewService(terms *store.TerminalStore, regions *store.RegionStore) *Service {
	return &Service{terms: terms, regions: regions}
}

// CreateTerminal registers a terminal after validating its region and code.
func (s *Service) CreateTerminal(ctx context.Context, t *model.Terminal) (*model.Terminal, error) {
	if t.Code == "" || t.Name == "" {
		return nil, model.NewError("create terminal", model.ErrInvalidInput)
	}
	if t.RegionID <= 0 {
		return nil, model.NewError("create terminal: region required", model.ErrInvalidInput)
	}
	if _, err := s.regions.Get(ctx, t.RegionID); err != nil {
		return nil, model.NewError("create terminal: region", model.ErrNotFound)
	}
	if !model.ValidTerminalStatus(t.Status) {
		t.Status = model.TerminalOnline
	}
	if _, err := s.terms.GetByCode(ctx, t.Code); err == nil {
		return nil, model.NewErrorCode("create terminal", "DUPLICATE_CODE", model.ErrDuplicate)
	}
	created, err := s.terms.Create(ctx, t)
	if err != nil {
		return nil, model.NewError("create terminal", err)
	}
	return created, nil
}

// UpdateTerminal persists mutable terminal fields, refusing to change region
// when the terminal has active drill history is out of scope here; the drill
// layer enforces frozen history via snapshots.
func (s *Service) UpdateTerminal(ctx context.Context, t *model.Terminal) error {
	if _, err := s.terms.Get(ctx, t.ID); err != nil {
		return model.NewError("update terminal", model.ErrNotFound)
	}
	if !model.ValidTerminalStatus(t.Status) {
		return model.NewError("update terminal: bad status", model.ErrInvalidInput)
	}
	if err := s.terms.Update(ctx, t); err != nil {
		return model.NewError("update terminal", err)
	}
	return nil
}

// Get returns a terminal by id.
func (s *Service) Get(ctx context.Context, id int64) (*model.Terminal, error) {
	t, err := s.terms.Get(ctx, id)
	if err != nil {
		return nil, model.NewError("get terminal", err)
	}
	return t, nil
}

// List returns all terminals.
func (s *Service) List(ctx context.Context) ([]*model.Terminal, error) {
	return s.terms.List(ctx, nil)
}

// ListByRegion returns terminals of one region.
func (s *Service) ListByRegion(ctx context.Context, regionID int64) ([]*model.Terminal, error) {
	if _, err := s.regions.Get(ctx, regionID); err != nil {
		return nil, model.NewError("list terminals: region", model.ErrNotFound)
	}
	return s.terms.List(ctx, &regionID)
}

// SupportsLanguage reports whether the terminal can render the language,
// treating the wildcard "*" as a match for any language.
func SupportsLanguage(t *model.Terminal, lang string) bool {
	if lang == "" {
		return true
	}
	for _, l := range t.Capability.Languages {
		if l == wildcardLanguage {
			return true
		}
		if strings.EqualFold(l, lang) {
			return true
		}
	}
	return false
}

// wildcardLanguage is the capability token a terminal declares when it can
// render drills in any language.
const wildcardLanguage = "*"

// HasBattery reports whether the terminal is a battery powered mobile device
// and how much capacity remains.
func HasBattery(t *model.Terminal) (bool, int) {
	if !t.Capability.IsMobile {
		return false, 0
	}
	return true, t.Capability.BatteryCap
}

// Describe builds a short human readable capability summary.
func Describe(t *model.Terminal) string {
	return fmt.Sprintf("%s(%s, lang=%s, vol=%d, mobile=%v)",
		t.Code, t.DeviceType, strings.Join(t.Capability.Languages, "/"),
		t.Capability.MaxVolume, t.Capability.IsMobile)
}
