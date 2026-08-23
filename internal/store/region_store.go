package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"task161-emergencycast/internal/model"
)

// RegionStore persists regions and their tree structure.
type RegionStore struct{ db *sql.DB }

// NewRegionStore creates a region store over the given handle.
func NewRegionStore(db *sql.DB) *RegionStore { return &RegionStore{db: db} }

const regionCols = "id, code, name, parent_id, level, language, active, created_at, updated_at"

func scanRegion(row interface{ Scan(...any) error }) (*model.Region, error) {
	var r model.Region
	var parent sql.NullInt64
	var created, updated string
	if err := row.Scan(&r.ID, &r.Code, &r.Name, &parent, &r.Level, &r.Language, &r.Active, &created, &updated); err != nil {
		return nil, err
	}
	if parent.Valid {
		p := parent.Int64
		r.ParentID = &p
	}
	r.CreatedAt, _ = time.Parse(time.RFC3339, created)
	r.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
	return &r, nil
}

// Create inserts a region and computes its level from the parent.
func (rs *RegionStore) Create(ctx context.Context, r *model.Region) (*model.Region, error) {
	if r.ParentID != nil {
		var lvl int
		if err := rs.db.QueryRowContext(ctx, "SELECT level FROM regions WHERE id=?", *r.ParentID).Scan(&lvl); err != nil {
			return nil, fmt.Errorf("parent: %w", err)
		}
		r.Level = lvl + 1
	}
	res, err := rs.db.ExecContext(ctx,
		"INSERT INTO regions(code,name,parent_id,level,language,active,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?)",
		r.Code, r.Name, r.ParentID, r.Level, r.Language, r.Active, r.CreatedAt.Format(time.RFC3339), r.UpdatedAt.Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	r.ID, _ = res.LastInsertId()
	return r, nil
}

// Get returns a region by id.
func (rs *RegionStore) Get(ctx context.Context, id int64) (*model.Region, error) {
	row := rs.db.QueryRowContext(ctx, "SELECT "+regionCols+" FROM regions WHERE id=?", id)
	r, err := scanRegion(row)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	return r, err
}

// GetByCode returns a region by its unique code.
func (rs *RegionStore) GetByCode(ctx context.Context, code string) (*model.Region, error) {
	row := rs.db.QueryRowContext(ctx, "SELECT "+regionCols+" FROM regions WHERE code=?", code)
	r, err := scanRegion(row)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	return r, err
}

// List returns all regions.
func (rs *RegionStore) List(ctx context.Context) ([]*model.Region, error) {
	rows, err := rs.db.QueryContext(ctx, "SELECT "+regionCols+" FROM regions ORDER BY level, code")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Region
	for rows.Next() {
		r, err := scanRegion(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Update persists mutable fields of a region.
func (rs *RegionStore) Update(ctx context.Context, r *model.Region) error {
	r.UpdatedAt = time.Now().UTC()
	_, err := rs.db.ExecContext(ctx,
		"UPDATE regions SET name=?, language=?, active=?, updated_at=? WHERE id=?",
		r.Name, r.Language, r.Active, r.UpdatedAt.Format(time.RFC3339), r.ID)
	return err
}

// Descendants returns the region plus all transitive children.
func (rs *RegionStore) Descendants(ctx context.Context, rootID int64) ([]*model.Region, error) {
	all, err := rs.List(ctx)
	if err != nil {
		return nil, err
	}
	children := map[int64][]*model.Region{}
	for _, r := range all {
		if r.ParentID != nil {
			children[*r.ParentID] = append(children[*r.ParentID], r)
		}
	}
	var out []*model.Region
	var walk func(id int64)
	walk = func(id int64) {
		for _, c := range children[id] {
			out = append(out, c)
			walk(c.ID)
		}
	}
	root, err := rs.Get(ctx, rootID)
	if err != nil {
		return nil, err
	}
	out = append(out, root)
	walk(rootID)
	return out, nil
}

// MarshalRegions serialises a region list to JSON (used for snapshots).
func MarshalRegions(rs []*model.Region) (string, error) {
	b, err := json.Marshal(rs)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
