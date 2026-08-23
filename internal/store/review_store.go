package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"task161-emergencycast/internal/model"
)

// ReviewStore persists drill reviews.
type ReviewStore struct{ db *sql.DB }

// NewReviewStore creates a review store over the given handle.
func NewReviewStore(db *sql.DB) *ReviewStore { return &ReviewStore{db: db} }

// Upsert saves a review for a drill, replacing any prior review.
func (rs *ReviewStore) Upsert(ctx context.Context, r *model.Review) (*model.Review, error) {
	r.CreatedAt = time.Now().UTC()
	regions, _ := json.Marshal(r.FailedRegions)
	if r.FailedRegions == nil {
		regions = []byte("[]")
	}
	_, err := rs.db.ExecContext(ctx, `
		INSERT INTO reviews(drill_id, drill_code, targeted_count, ack_count, nack_count, timeout_count, failed_regions, summary, created_at)
		VALUES (?,?,?,?,?,?,?,?,?)
		ON CONFLICT(drill_id) DO UPDATE SET
			targeted_count=excluded.targeted_count,
			ack_count=excluded.ack_count,
			nack_count=excluded.nack_count,
			timeout_count=excluded.timeout_count,
			failed_regions=excluded.failed_regions,
			summary=excluded.summary,
			created_at=excluded.created_at`,
		r.DrillID, r.DrillCode, r.TargetedCount, r.AckCount, r.NackCount, r.TimeoutCount,
		string(regions), r.Summary, r.CreatedAt.Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	return r, nil
}

// GetByDrill returns the review of a drill.
func (rs *ReviewStore) GetByDrill(ctx context.Context, drillID int64) (*model.Review, error) {
	var r model.Review
	var regions string
	var created string
	err := rs.db.QueryRowContext(ctx, `
		SELECT id, drill_id, drill_code, targeted_count, ack_count, nack_count, timeout_count, failed_regions, summary, created_at
		FROM reviews WHERE drill_id=?`, drillID).
		Scan(&r.ID, &r.DrillID, &r.DrillCode, &r.TargetedCount, &r.AckCount, &r.NackCount,
			&r.TimeoutCount, &regions, &r.Summary, &created)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal([]byte(regions), &r.FailedRegions)
	r.CreatedAt, _ = time.Parse(time.RFC3339, created)
	return &r, nil
}

// List returns all reviews ordered by drill id descending.
func (rs *ReviewStore) List(ctx context.Context) ([]*model.Review, error) {
	rows, err := rs.db.QueryContext(ctx, `
		SELECT id, drill_id, drill_code, targeted_count, ack_count, nack_count, timeout_count, failed_regions, summary, created_at
		FROM reviews ORDER BY drill_id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Review
	for rows.Next() {
		var r model.Review
		var regions string
		var created string
		if err := rows.Scan(&r.ID, &r.DrillID, &r.DrillCode, &r.TargetedCount, &r.AckCount, &r.NackCount,
			&r.TimeoutCount, &regions, &r.Summary, &created); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(regions), &r.FailedRegions)
		r.CreatedAt, _ = time.Parse(time.RFC3339, created)
		out = append(out, &r)
	}
	return out, rows.Err()
}
