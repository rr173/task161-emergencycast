package service

import (
	"context"
	"errors"
	"testing"

	"task161-emergencycast/internal/model"
)

func TestRetiredTemplateRejectsNewDrill(t *testing.T) {
	app, _ := newTestApp(t)
	ctx := context.Background()
	d := seedStandardDataset(t, app)
	if _, err := app.Template.Retire(ctx, d.TemplateID); err != nil {
		t.Fatalf("retire template: %v", err)
	}
	// Retire must persist retired status, not silently keep it active.
	tpl, err := app.Template.Get(ctx, d.TemplateID)
	if err != nil {
		t.Fatalf("get template: %v", err)
	}
	if tpl.Status != model.TemplateRetired {
		t.Fatalf("expected template retired, got %s", tpl.Status)
	}
	if _, err := app.Drill.Create(ctx, "TT-RETIRED", "blocked new drill", d.TemplateID, "zh", 80, nil); err == nil {
		t.Fatal("expected a retired template to reject a new drill")
	}
}

func TestDraftTemplateRejectsNewDrill(t *testing.T) {
	app, _ := newTestApp(t)
	ctx := context.Background()
	tpl, err := app.Template.CreateTemplate(ctx, &model.BroadcastTemplate{
		Code: "TT-DRAFT-TPL", Name: "Draft Template", Language: "zh", Priority: 80,
		Content: "draft alert", MaxTTL: 300, Status: model.TemplateDraft,
	})
	if err != nil {
		t.Fatalf("create template: %v", err)
	}
	_, err = app.Drill.Create(ctx, "TT-DRAFT-DRILL", "draft blocked", tpl.ID, "zh", 80, nil)
	if err == nil {
		t.Fatal("expected a draft template to reject a new drill")
	}
	if !errors.Is(err, model.ErrForbiddenState) {
		t.Fatalf("expected ErrForbiddenState, got %v", err)
	}
}

