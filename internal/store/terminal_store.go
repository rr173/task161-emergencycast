package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"task161-emergencycast/internal/model"
)

// TerminalStore persists terminals and their capability declarations.
type TerminalStore struct{ db *sql.DB }

// NewTerminalStore creates a terminal store over the given handle.
func NewTerminalStore(db *sql.DB) *TerminalStore { return &TerminalStore{db: db} }

const terminalCols = "id, code, name, region_id, device_type, status, languages, max_volume, is_mobile, has_display, battery_cap, created_at, updated_at"

func scanTerminal(row interface{ Scan(...any) error }) (*model.Terminal, error) {
	var t model.Terminal
	var langs string
	var created, updated string
	if err := row.Scan(&t.ID, &t.Code, &t.Name, &t.RegionID, &t.DeviceType, &t.Status,
		&langs, &t.Capability.MaxVolume, &t.Capability.IsMobile, &t.Capability.HasDisplay,
		&t.Capability.BatteryCap, &created, &updated); err != nil {
		return nil, err
	}
	_ = json.Unmarshal([]byte(langs), &t.Capability.Languages)
	t.CreatedAt, _ = time.Parse(time.RFC3339, created)
	t.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
	return &t, nil
}

func marshalLanguages(langs []string) string {
	if langs == nil {
		langs = []string{}
	}
	b, _ := json.Marshal(langs)
	return string(b)
}

// Create inserts a terminal.
func (ts *TerminalStore) Create(ctx context.Context, t *model.Terminal) (*model.Terminal, error) {
	now := time.Now().UTC()
	t.CreatedAt, t.UpdatedAt = now, now
	res, err := ts.db.ExecContext(ctx,
		"INSERT INTO terminals(code,name,region_id,device_type,status,languages,max_volume,is_mobile,has_display,battery_cap,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?)",
		t.Code, t.Name, t.RegionID, t.DeviceType, t.Status, marshalLanguages(t.Capability.Languages),
		t.Capability.MaxVolume, t.Capability.IsMobile, t.Capability.HasDisplay, t.Capability.BatteryCap,
		now.Format(time.RFC3339), now.Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	t.ID, _ = res.LastInsertId()
	return t, nil
}

// Get returns a terminal by id.
func (ts *TerminalStore) Get(ctx context.Context, id int64) (*model.Terminal, error) {
	row := ts.db.QueryRowContext(ctx, "SELECT "+terminalCols+" FROM terminals WHERE id=?", id)
	t, err := scanTerminal(row)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	return t, err
}

// GetByCode returns a terminal by unique code.
func (ts *TerminalStore) GetByCode(ctx context.Context, code string) (*model.Terminal, error) {
	row := ts.db.QueryRowContext(ctx, "SELECT "+terminalCols+" FROM terminals WHERE code=?", code)
	t, err := scanTerminal(row)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	return t, err
}

// List returns terminals, optionally filtered by region.
func (ts *TerminalStore) List(ctx context.Context, regionID *int64) ([]*model.Terminal, error) {
	q := "SELECT " + terminalCols + " FROM terminals"
	var args []any
	if regionID != nil {
		q += " WHERE region_id=?"
		args = append(args, *regionID)
	}
	q += " ORDER BY code"
	rows, err := ts.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Terminal
	for rows.Next() {
		t, err := scanTerminal(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// Update persists mutable fields of a terminal.
func (ts *TerminalStore) Update(ctx context.Context, t *model.Terminal) error {
	t.UpdatedAt = time.Now().UTC()
	_, err := ts.db.ExecContext(ctx,
		"UPDATE terminals SET name=?, region_id=?, device_type=?, status=?, languages=?, max_volume=?, is_mobile=?, has_display=?, battery_cap=?, updated_at=? WHERE id=?",
		t.Name, t.RegionID, t.DeviceType, t.Status, marshalLanguages(t.Capability.Languages),
		t.Capability.MaxVolume, t.Capability.IsMobile, t.Capability.HasDisplay, t.Capability.BatteryCap,
		t.UpdatedAt.Format(time.RFC3339), t.ID)
	return err
}

// ListByRegionIDs returns terminals whose region is in the given set.
func (ts *TerminalStore) ListByRegionIDs(ctx context.Context, regionIDs []int64) ([]*model.Terminal, error) {
	if len(regionIDs) == 0 {
		return nil, nil
	}
	placeholders := ""
	for i := range regionIDs {
		if i > 0 {
			placeholders += ","
		}
		placeholders += "?"
	}
	args := make([]any, 0, len(regionIDs))
	for _, id := range regionIDs {
		args = append(args, id)
	}
	q := fmt.Sprintf("SELECT %s FROM terminals WHERE region_id IN (%s) ORDER BY code", terminalCols, placeholders)
	rows, err := ts.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Terminal
	for rows.Next() {
		t, err := scanTerminal(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
