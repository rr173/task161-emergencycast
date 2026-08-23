package service

import (
	"context"
	"testing"

	"task161-emergencycast/internal/model"
)

func TestLaunchKeepsFrozenPlanAfterTerminalChange(t *testing.T) {
	app, _ := newTestApp(t)
	ctx := context.Background()
	d := seedStandardDataset(t, app)
	if _, err := app.Drill.Validate(ctx, d.ID); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if _, err := app.Drill.Launch(ctx, d.ID); err != nil {
		t.Fatalf("launch: %v", err)
	}

	terminal, err := app.Terminal.Get(ctx, 1)
	if err != nil {
		t.Fatalf("get terminal: %v", err)
	}
	terminal.Status = model.TerminalOffline
	if err := app.Terminal.UpdateTerminal(ctx, terminal); err != nil {
		t.Fatalf("update terminal: %v", err)
	}

	decisions, _, err := app.Drill.Plan(ctx, d.ID)
	if err != nil {
		t.Fatalf("read frozen plan: %v", err)
	}
	if len(decisions) != 1 || decisions[0].Action != model.ActionDeliver {
		t.Fatalf("frozen plan changed after terminal update: %#v", decisions)
	}
}
