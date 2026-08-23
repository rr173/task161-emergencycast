package store

import (
	"context"
	"database/sql"
	"time"

	"task161-emergencycast/internal/model"
)

// ReceiptStore persists delivery receipts per drill per terminal.
type ReceiptStore struct{ db *sql.DB }

// NewReceiptStore creates a receipt store over the given handle.
func NewReceiptStore(db *sql.DB) *ReceiptStore { return &ReceiptStore{db: db} }

// Insert records a receipt. The UNIQUE constraint on (drill_id, terminal_id)
// guarantees that an idempotent retry of the same drill cannot double count a
// terminal: a duplicate insert is a no-op, and Insert always returns the
// canonical row already stored for the pair, so callers get the same receipt
// on every retry.
func (r *ReceiptStore) Insert(ctx context.Context, rec *model.Receipt) (*model.Receipt, error) {
	rec.CreatedAt = time.Now().UTC()
	// ON CONFLICT DO NOTHING turns a duplicate into a harmless no-op so an
	// idempotent retry never surfaces a constraint error. The row that survives
	// (the original on retry, the new one otherwise) is fetched back below.
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO receipts(drill_id, terminal_id, terminal_code, outcome, error_code, message, attempt, created_at)
		VALUES (?,?,?,?,?,?,?,?)
		ON CONFLICT(drill_id, terminal_id) DO NOTHING`,
		rec.DrillID, rec.TerminalID, rec.TerminalCode, rec.Outcome, rec.ErrorCode, rec.Message,
		rec.Attempt, rec.CreatedAt.Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	// Fetch the canonical row so the caller always receives the persisted field
	// values, including the original outcome/message on an idempotent retry.
	var (
		id      int64
		outcome string
		errCode string
		msg     string
		attempt int
		created string
	)
	err = r.db.QueryRowContext(ctx, `
		SELECT id, outcome, error_code, message, attempt, created_at
		FROM receipts WHERE drill_id=? AND terminal_id=?`,
		rec.DrillID, rec.TerminalID).Scan(&id, &outcome, &errCode, &msg, &attempt, &created)
	if err != nil {
		return nil, err
	}
	rec.ID = id
	rec.Outcome = outcome
	rec.ErrorCode = errCode
	rec.Message = msg
	rec.Attempt = attempt
	rec.CreatedAt, _ = time.Parse(time.RFC3339, created)
	return rec, nil
}

// ListByDrill returns all receipts of a drill.
func (r *ReceiptStore) ListByDrill(ctx context.Context, drillID int64) ([]*model.Receipt, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, drill_id, terminal_id, terminal_code, outcome, error_code, message, attempt, created_at
		FROM receipts WHERE drill_id=? ORDER BY terminal_code`, drillID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Receipt
	for rows.Next() {
		var rec model.Receipt
		var created string
		if err := rows.Scan(&rec.ID, &rec.DrillID, &rec.TerminalID, &rec.TerminalCode,
			&rec.Outcome, &rec.ErrorCode, &rec.Message, &rec.Attempt, &created); err != nil {
			return nil, err
		}
		rec.CreatedAt, _ = time.Parse(time.RFC3339, created)
		out = append(out, &rec)
	}
	return out, rows.Err()
}

// CountByOutcome returns how many receipts of a drill have the given outcome.
func (r *ReceiptStore) CountByOutcome(ctx context.Context, drillID int64, outcome string) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM receipts WHERE drill_id=? AND outcome=?", drillID, outcome).Scan(&n)
	return n, err
}

// Exists reports whether a receipt already exists for the drill/terminal pair.
func (r *ReceiptStore) Exists(ctx context.Context, drillID, terminalID int64) (bool, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM receipts WHERE drill_id=? AND terminal_id=?", drillID, terminalID).Scan(&n)
	return n > 0, err
}
