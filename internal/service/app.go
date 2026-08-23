// Package service wires stores and domain services into the application
// facade used by the HTTP layer and the self-check.
package service

import (
	"context"

	"task161-emergencycast/internal/drill"
	"task161-emergencycast/internal/planner"
	"task161-emergencycast/internal/receipt"
	"task161-emergencycast/internal/region"
	"task161-emergencycast/internal/review"
	"task161-emergencycast/internal/store"
	"task161-emergencycast/internal/template"
	"task161-emergencycast/internal/terminal"
)

// App is the composition root exposing all domain capabilities.
type App struct {
	Store    *store.Store
	Region   *region.Service
	Terminal *terminal.Service
	Template *template.Service
	Planner  *planner.Planner
	Drill    *drill.Service
	Receipt  *receipt.Service
	Review   *review.Service
}

// New builds the application from an open store.
func New(st *store.Store) *App {
	regions := store.NewRegionStore(st.DB())
	terms := store.NewTerminalStore(st.DB())
	tpls := store.NewTemplateStore(st.DB())
	drills := store.NewDrillStore(st.DB())
	routes := store.NewRouteStore(st.DB())
	recs := store.NewReceiptStore(st.DB())
	reviews := store.NewReviewStore(st.DB())

	regionSvc := region.NewService(regions, terms)
	termSvc := terminal.NewService(terms, regions)
	tplSvc := template.NewService(tpls)
	plannerSvc := planner.NewPlanner(regionSvc, termSvc)
	drillSvc := drill.NewService(st, drills, routes, recs, reviews, regionSvc, tplSvc, plannerSvc)
	receiptSvc := receipt.NewService(recs, drills, routes, termSvc)
	reviewSvc := review.NewService(reviews, drills, routes, regions, receiptSvc)

	return &App{
		Store:    st,
		Region:   regionSvc,
		Terminal: termSvc,
		Template: tplSvc,
		Planner:  plannerSvc,
		Drill:    drillSvc,
		Receipt:  receiptSvc,
		Review:   reviewSvc,
	}
}

// Recover verifies the database is reachable and returns a summary of
// persisted entities. It is called at startup so misconfigured databases fail
// fast before the HTTP server starts.
//
// The store is configured with SetMaxOpenConns(1), so each query must release
// its connection before the next one runs. QueryRowContext acquires, scans, and
// releases the connection within a single call, leaving the pool free for the
// next count. Using QueryContext here would hold the lone connection open on
// the returned *Rows until Recover returns, deadlocking the subsequent counts.
func (a *App) Recover(ctx context.Context) (map[string]int, error) {
	var regionCount, terminalCount, drillCount int
	if err := a.Store.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM regions").Scan(&regionCount); err != nil {
		return nil, err
	}
	if err := a.Store.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM terminals").Scan(&terminalCount); err != nil {
		return nil, err
	}
	if err := a.Store.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM drills").Scan(&drillCount); err != nil {
		return nil, err
	}

	return map[string]int{
		"regions":   regionCount,
		"terminals": terminalCount,
		"drills":    drillCount,
	}, nil
}
