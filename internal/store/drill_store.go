package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"task161-emergencycast/internal/model"
)

// DrillStore persists drill messages, their frozen plans and receipts.
type DrillStore struct{ db *sql.DB }

// NewDrillStore creates a drill store over the given handle.
func NewDrillStore(db *sql.DB) *DrillStore { return &DrillStore{db: db} }

const drillCols = "id, code, title, template_id, template_version, language, priority, target_regions, status, plan_snapshot, created_at, updated_at, launched_at, sealed_at"

func scanDrill(row interface{ Scan(...any) error }) (*model.DrillMessage, error) {
	var d model.DrillMessage
	var regions string
	var created, updated string
	var launched, sealed sql.NullString
	var status string
	if err := row.Scan(&d.ID, &d.Code, &d.Title, &d.TemplateID, &d.TemplateVer, &d.Language, &d.Priority,
		&regions, &status, &d.PlanSnapshot, &created, &updated, &launched, &sealed); err != nil {
		return nil, err
	}
	d.Status = model.DrillStatus(status)
	_ = json.Unmarshal([]byte(regions), &d.TargetRegions)
	d.CreatedAt, _ = time.Parse(time.RFC3339, created)
	d.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
	if launched.Valid {
		if t, err := time.Parse(time.RFC3339, launched.String); err == nil {
			d.LaunchedAt = &t
		}
	}
	if sealed.Valid {
		if t, err := time.Parse(time.RFC3339, sealed.String); err == nil {
			d.SealedAt = &t
		}
	}
	return &d, nil
}

func marshalInts(v []int64) string {
	if v == nil {
		v = []int64{}
	}
	b, _ := json.Marshal(v)
	return string(b)
}

// Create inserts a drill message.
func (ds *DrillStore) Create(ctx context.Context, d *model.DrillMessage) (*model.DrillMessage, error) {
	now := time.Now().UTC()
	d.CreatedAt, d.UpdatedAt = now, now
	res, err := ds.db.ExecContext(ctx,
		"INSERT INTO drills(code,title,template_id,template_version,language,priority,target_regions,status,plan_snapshot,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?)",
		d.Code, d.Title, d.TemplateID, d.TemplateVer, d.Language, d.Priority,
		marshalInts(d.TargetRegions), string(d.Status), d.PlanSnapshot,
		now.Format(time.RFC3339), now.Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	d.ID, _ = res.LastInsertId()
	return d, nil
}

// Get returns a drill by id.
func (ds *DrillStore) Get(ctx context.Context, id int64) (*model.DrillMessage, error) {
	row := ds.db.QueryRowContext(ctx, "SELECT "+drillCols+" FROM drills WHERE id=?", id)
	d, err := scanDrill(row)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	return d, err
}

// GetByCode returns a drill by unique code.
func (ds *DrillStore) GetByCode(ctx context.Context, code string) (*model.DrillMessage, error) {
	row := ds.db.QueryRowContext(ctx, "SELECT "+drillCols+" FROM drills WHERE code=?", code)
	d, err := scanDrill(row)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	return d, err
}

// List returns drills ordered by creation time descending.
func (ds *DrillStore) List(ctx context.Context) ([]*model.DrillMessage, error) {
	rows, err := ds.db.QueryContext(ctx, "SELECT "+drillCols+" FROM drills ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.DrillMessage
	for rows.Next() {
		d, err := scanDrill(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// UpdateStatus transitions a drill and refreshes its updated_at.
func (ds *DrillStore) UpdateStatus(ctx context.Context, d *model.DrillMessage, status model.DrillStatus) error {
	d.Status = status
	d.UpdatedAt = time.Now().UTC()
	_, err := ds.db.ExecContext(ctx, "UPDATE drills SET status=?, updated_at=? WHERE id=?",
		string(status), d.UpdatedAt.Format(time.RFC3339), d.ID)
	return err
}

// UpdateStatusTx is the transactional variant of UpdateStatus.
func (ds *DrillStore) UpdateStatusTx(ctx context.Context, tx *sql.Tx, d *model.DrillMessage, status model.DrillStatus) error {
	d.Status = status
	d.UpdatedAt = time.Now().UTC()
	_, err := tx.ExecContext(ctx, "UPDATE drills SET status=?, updated_at=? WHERE id=?",
		string(status), d.UpdatedAt.Format(time.RFC3339), d.ID)
	return err
}

// UpdatePlan persists the frozen plan snapshot at launch time.
func (ds *DrillStore) UpdatePlan(ctx context.Context, d *model.DrillMessage, snapshot string) error {
	now := time.Now().UTC()
	d.PlanSnapshot = snapshot
	d.UpdatedAt = now
	_, err := ds.db.ExecContext(ctx, "UPDATE drills SET plan_snapshot=?, launched_at=?, updated_at=? WHERE id=?",
		snapshot, now.Format(time.RFC3339), now.Format(time.RFC3339), d.ID)
	return err
}

// UpdatePlanTx is the transactional variant of UpdatePlan.
func (ds *DrillStore) UpdatePlanTx(ctx context.Context, tx *sql.Tx, d *model.DrillMessage, snapshot string) error {
	now := time.Now().UTC()
	d.PlanSnapshot = snapshot
	d.UpdatedAt = now
	_, err := tx.ExecContext(ctx, "UPDATE drills SET plan_snapshot=?, launched_at=?, updated_at=? WHERE id=?",
		snapshot, now.Format(time.RFC3339), now.Format(time.RFC3339), d.ID)
	return err
}

// Seal freezes a drill forever.
func (ds *DrillStore) Seal(ctx context.Context, d *model.DrillMessage) error {
	now := time.Now().UTC()
	d.Status = model.DrillSealed
	d.SealedAt = &now
	d.UpdatedAt = now
	_, err := ds.db.ExecContext(ctx, "UPDATE drills SET status=?, sealed_at=?, updated_at=? WHERE id=?",
		string(model.DrillSealed), now.Format(time.RFC3339), now.Format(time.RFC3339), d.ID)
	return err
}
