package store

import (
	"context"
	"database/sql"
	"time"

	"task161-emergencycast/internal/model"
)

// TemplateStore persists broadcast templates.
type TemplateStore struct{ db *sql.DB }

// NewTemplateStore creates a template store over the given handle.
func NewTemplateStore(db *sql.DB) *TemplateStore { return &TemplateStore{db: db} }

const templateCols = "id, code, name, language, priority, content, max_ttl, status, version, created_at, updated_at"

func scanTemplate(row interface{ Scan(...any) error }) (*model.BroadcastTemplate, error) {
	var t model.BroadcastTemplate
	var created, updated string
	if err := row.Scan(&t.ID, &t.Code, &t.Name, &t.Language, &t.Priority, &t.Content,
		&t.MaxTTL, &t.Status, &t.Version, &created, &updated); err != nil {
		return nil, err
	}
	t.CreatedAt, _ = time.Parse(time.RFC3339, created)
	t.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
	return &t, nil
}

// Create inserts a template at version 1.
func (tpl *TemplateStore) Create(ctx context.Context, t *model.BroadcastTemplate) (*model.BroadcastTemplate, error) {
	now := time.Now().UTC()
	t.CreatedAt, t.UpdatedAt = now, now
	if t.Version == 0 {
		t.Version = 1
	}
	if t.Status == "" {
		t.Status = model.TemplateDraft
	}
	res, err := tpl.db.ExecContext(ctx,
		"INSERT INTO templates(code,name,language,priority,content,max_ttl,status,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?)",
		t.Code, t.Name, t.Language, t.Priority, t.Content, t.MaxTTL, t.Status, t.Version,
		now.Format(time.RFC3339), now.Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	t.ID, _ = res.LastInsertId()
	return t, nil
}

// Get returns a template by id.
func (tpl *TemplateStore) Get(ctx context.Context, id int64) (*model.BroadcastTemplate, error) {
	row := tpl.db.QueryRowContext(ctx, "SELECT "+templateCols+" FROM templates WHERE id=?", id)
	t, err := scanTemplate(row)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	return t, err
}

// GetByCode returns a template by unique code.
func (tpl *TemplateStore) GetByCode(ctx context.Context, code string) (*model.BroadcastTemplate, error) {
	row := tpl.db.QueryRowContext(ctx, "SELECT "+templateCols+" FROM templates WHERE code=?", code)
	t, err := scanTemplate(row)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	return t, err
}

// List returns templates, optionally filtered by status.
func (tpl *TemplateStore) List(ctx context.Context, status string) ([]*model.BroadcastTemplate, error) {
	q := "SELECT " + templateCols + " FROM templates"
	var args []any
	if status != "" {
		q += " WHERE status=?"
		args = append(args, status)
	}
	q += " ORDER BY code"
	rows, err := tpl.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.BroadcastTemplate
	for rows.Next() {
		t, err := scanTemplate(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// Update persists mutable fields of a template and bumps its version when
// content or language changes. The status (e.g. active vs retired) is written
// as-is from the caller so Retire can persist retired templates.
func (tpl *TemplateStore) Update(ctx context.Context, t *model.BroadcastTemplate) error {
	t.UpdatedAt = time.Now().UTC()
	t.Version++
	_, err := tpl.db.ExecContext(ctx,
		"UPDATE templates SET name=?, language=?, priority=?, content=?, max_ttl=?, status=?, version=?, updated_at=? WHERE id=?",
		t.Name, t.Language, t.Priority, t.Content, t.MaxTTL, t.Status, t.Version,
		t.UpdatedAt.Format(time.RFC3339), t.ID)
	return err
}
