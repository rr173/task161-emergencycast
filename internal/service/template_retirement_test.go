package service

import (
	"context"
	"testing"
)

func TestRetiredTemplateRejectsNewDrill(t *testing.T) {
	app, _ := newTestApp(t)
	ctx := context.Background()
	d := seedStandardDataset(t, app)
	if _, err := app.Template.Retire(ctx, d.TemplateID); err != nil {
		t.Fatalf("retire template: %v", err)
	}
	if _, err := app.Drill.Create(ctx, "TT-RETIRED", "blocked new drill", d.TemplateID, "zh", 80, nil); err == nil {
		t.Fatal("expected a retired template to reject a new drill")
	}
}
