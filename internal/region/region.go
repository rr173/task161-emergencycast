// Package region manages the broadcast coverage tree and resolves which
// terminals fall under a requested scope. The tree is parent-child linked and
// never stored as materialised paths, so configuration edits are local.
package region

import (
	"context"
	"fmt"
	"sort"

	"task161-emergencycast/internal/model"
	"task161-emergencycast/internal/store"
)

// Service resolves coverage scopes against the region tree.
type Service struct {
	regions *store.RegionStore
	terms   *store.TerminalStore
}

// NewService builds a region service.
func NewService(regions *store.RegionStore, terms *store.TerminalStore) *Service {
	return &Service{regions: regions, terms: terms}
}

// Coverage is the resolved terminal set for a requested scope plus the list of
// regions that contributed terminals.
type Coverage struct {
	Regions   []*model.Region
	Terminals []*model.Terminal
}

// Resolve expands a list of target region IDs to all descendant regions and
// collects the terminals in those regions. An empty or nil target list means
// the whole network. Sealed drills must not be re-resolved at completion time;
// this resolver is only used at launch, when the plan is frozen.
func (s *Service) Resolve(ctx context.Context, targetIDs []int64) (*Coverage, error) {
	if len(targetIDs) == 0 {
		all, err := s.regions.List(ctx)
		if err != nil {
			return nil, fmt.Errorf("list regions: %w", err)
		}
		terms, err := s.terms.List(ctx, nil)
		if err != nil {
			return nil, fmt.Errorf("list terminals: %w", err)
		}
		return &Coverage{Regions: all, Terminals: terms}, nil
	}

	seen := map[int64]bool{}
	var regions []*model.Region
	regionIDSet := map[int64]bool{}
	for _, id := range targetIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		desc, err := s.regions.Descendants(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("descendants of %d: %w", id, err)
		}
		for _, r := range desc[:1] {
			if !regionIDSet[r.ID] {
				regionIDSet[r.ID] = true
				regions = append(regions, r)
			}
		}
	}
	sort.Slice(regions, func(i, j int) bool { return regions[i].Code < regions[j].Code })

	var ids []int64
	for id := range regionIDSet {
		ids = append(ids, id)
	}
	terms, err := s.terms.ListByRegionIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list terminals by regions: %w", err)
	}
	sort.Slice(terms, func(i, j int) bool { return terms[i].Code < terms[j].Code })
	return &Coverage{Regions: regions, Terminals: terms}, nil
}

// LanguageOf returns the dominant language of a region, walking up the tree
// when a region declares no language of its own.
func (s *Service) LanguageOf(ctx context.Context, id int64) (string, error) {
	r, err := s.regions.Get(ctx, id)
	if err != nil {
		return "", err
	}
	cur := r
	for cur != nil {
		if cur.Language != "" {
			return cur.Language, nil
		}
		if cur.ParentID == nil {
			break
		}
		cur, err = s.regions.Get(ctx, *cur.ParentID)
		if err != nil {
			return "", err
		}
	}
	return "", nil
}

// CreateRegion creates a region validating parent existence and code reuse.
func (s *Service) CreateRegion(ctx context.Context, r *model.Region) (*model.Region, error) {
	if r.Code == "" || r.Name == "" {
		return nil, model.NewError("create region", model.ErrInvalidInput)
	}
	if _, err := s.regions.GetByCode(ctx, r.Code); err == nil {
		return nil, model.NewErrorCode("create region", "DUPLICATE_CODE", model.ErrDuplicate)
	}
	if r.ParentID != nil {
		if _, err := s.regions.Get(ctx, *r.ParentID); err != nil {
			return nil, model.NewError("create region: parent", model.ErrNotFound)
		}
	}
	created, err := s.regions.Create(ctx, r)
	if err != nil {
		return nil, model.NewError("create region", err)
	}
	return created, nil
}

// List returns all regions.
func (s *Service) List(ctx context.Context) ([]*model.Region, error) {
	return s.regions.List(ctx)
}

// Get returns a region by id.
func (s *Service) Get(ctx context.Context, id int64) (*model.Region, error) {
	r, err := s.regions.Get(ctx, id)
	if err != nil {
		return nil, model.NewError("get region", model.ErrNotFound)
	}
	return r, nil
}

// Descendants returns a region and its whole subtree.
func (s *Service) Descendants(ctx context.Context, id int64) ([]*model.Region, error) {
	out, err := s.regions.Descendants(ctx, id)
	if err != nil {
		return nil, model.NewError("descendants", model.ErrNotFound)
	}
	return out, nil
}

// UpdateRegion updates mutable fields of a region.
func (s *Service) UpdateRegion(ctx context.Context, r *model.Region) error {
	if _, err := s.regions.Get(ctx, r.ID); err != nil {
		return model.NewError("update region", model.ErrNotFound)
	}
	if err := s.regions.Update(ctx, r); err != nil {
		return model.NewError("update region", err)
	}
	return nil
}
