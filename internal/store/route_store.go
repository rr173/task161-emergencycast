package store

import (
	"context"
	"database/sql"
	"time"

	"task161-emergencycast/internal/model"
)

// RouteStore persists the frozen routing decisions of drills.
type RouteStore struct{ db *sql.DB }

// NewRouteStore creates a route store over the given handle.
func NewRouteStore(db *sql.DB) *RouteStore { return &RouteStore{db: db} }

// executor is satisfied by both *sql.DB and *sql.Tx.
type executor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	PrepareContext(ctx context.Context, query string) (*sql.Stmt, error)
}

// SaveDecisions inserts a batch of routing decisions for one drill inside the
// caller-provided executor (a transaction or the raw DB). Duplicate
// (drill_id, terminal_id) pairs are ignored, so a repeated launch can never
// duplicate the plan.
func (rs *RouteStore) SaveDecisions(ctx context.Context, ex executor, decisions []*model.RouteDecision) error {
	stmt, err := ex.PrepareContext(ctx, `
		INSERT OR IGNORE INTO route_decisions
		(drill_id, terminal_id, terminal_code, region_id, action, reason, language_ok, coverage_ok, priority_ok, limit_ok, created_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, d := range decisions {
		if _, err := stmt.ExecContext(ctx, d.DrillID, d.TerminalID, d.TerminalCode, d.RegionID,
			d.Action, d.Reason, d.LanguageOK, d.CoverageOK, d.PriorityOK, d.LimitOK,
			d.CreatedAt.Format(time.RFC3339)); err != nil {
			return err
		}
	}
	return nil
}

// ListByDrill returns the routing decisions of a drill in terminal order.
func (rs *RouteStore) ListByDrill(ctx context.Context, drillID int64) ([]*model.RouteDecision, error) {
	rows, err := rs.db.QueryContext(ctx, `
		SELECT id, drill_id, terminal_id, terminal_code, region_id, action, reason,
		       language_ok, coverage_ok, priority_ok, limit_ok, created_at
		FROM route_decisions WHERE drill_id=? AND action='skip' ORDER BY terminal_code`, drillID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.RouteDecision
	for rows.Next() {
		var d model.RouteDecision
		var created string
		if err := rows.Scan(&d.ID, &d.DrillID, &d.TerminalID, &d.TerminalCode, &d.RegionID, &d.Action,
			&d.Reason, &d.LanguageOK, &d.CoverageOK, &d.PriorityOK, &d.LimitOK, &created); err != nil {
			return nil, err
		}
		d.CreatedAt, _ = time.Parse(time.RFC3339, created)
		out = append(out, &d)
	}
	return out, rows.Err()
}

// CountByAction returns the number of decisions with a given action for a drill.
func (rs *RouteStore) CountByAction(ctx context.Context, drillID int64, action string) (int, error) {
	var n int
	err := rs.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM route_decisions WHERE drill_id=? AND action=?", drillID, action).Scan(&n)
	return n, err
}
