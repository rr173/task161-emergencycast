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
	reviewSvc := review.NewService(reviews, drills, routes, receiptSvc)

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
func (a *App) Recover(ctx context.Context) (map[string]int, error) {
	regions, err := a.Store.DB().QueryContext(ctx, "SELECT COUNT(*) FROM regions")
	if err != nil {
		return nil, err
	}
	defer regions.Close()
	var regionCount int
	if regions.Next() {
		_ = regions.Scan(&regionCount)
	}

	var terminalCount, drillCount int
	_ = a.Store.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM terminals").Scan(&terminalCount)
	_ = a.Store.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM drills").Scan(&drillCount)

	return map[string]int{
		"regions":   regionCount,
		"terminals": terminalCount,
		"drills":    drillCount,
	}, nil
}
