package service

import (
	"context"
	"testing"

	"task161-emergencycast/internal/model"
)

func TestParentRegionTargetExpandsToChildTerminals(t *testing.T) {
	app, _ := newTestApp(t)
	ctx := context.Background()
	seed := seedStandardDataset(t, app)
	regions, err := app.Region.List(ctx)
	if err != nil {
		t.Fatalf("list regions: %v", err)
	}
	if len(regions) != 2 {
		t.Fatalf("expected province and city, got %d regions", len(regions))
	}
	var parentID int64
	for _, r := range regions {
		if r.ParentID == nil {
			parentID = r.ID
		}
	}
	d, err := app.Drill.Create(ctx, "TT-SCOPE", "parent scope", seed.TemplateID, "zh", 80, []int64{parentID})
	if err != nil {
		t.Fatalf("create scoped drill: %v", err)
	}
	if _, err := app.Drill.Validate(ctx, d.ID); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if _, err := app.Drill.Launch(ctx, d.ID); err != nil {
		t.Fatalf("launch: %v", err)
	}
	decisions, _, err := app.Drill.Plan(ctx, d.ID)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if len(decisions) != 1 || decisions[0].TerminalCode != "TT-1" || decisions[0].Action != model.ActionDeliver {
		t.Fatalf("parent scope did not include child terminal: %#v", decisions)
	}
}
