package service

import (
	"context"
	"testing"

	"task161-emergencycast/internal/model"
)

// TestWildcardLanguageTerminalReceivesAnyLanguageDrill reproduces the
// planner crash that operators hit: a terminal declaring only the wildcard
// language "*" must receive drills in any language instead of panicking with
// an index out of range in terminal.SupportsLanguage.
func TestWildcardLanguageTerminalReceivesAnyLanguageDrill(t *testing.T) {
	app, _ := newTestApp(t)
	ctx := context.Background()

	province, err := app.Region.CreateRegion(ctx, model.NewRegion("WL-REGION", "Wild Province", nil, "zh"))
	if err != nil {
		t.Fatalf("create province: %v", err)
	}
	city, err := app.Region.CreateRegion(ctx, model.NewRegion("WL-CITY", "Wild City", &province.ID, "zh"))
	if err != nil {
		t.Fatalf("create city: %v", err)
	}
	// A single-language wildcard terminal: exactly the shape that used to
	// panic on t.Capability.Languages[1].
	if _, err := app.Terminal.CreateTerminal(ctx, &model.Terminal{
		Code: "WL-1", Name: "Universal Siren", RegionID: city.ID, DeviceType: "siren",
		Status: model.TerminalOnline,
		Capability: model.TerminalCapability{
			Languages: []string{"*"}, MaxVolume: 100, HasDisplay: true, BatteryCap: 100,
		},
	}); err != nil {
		t.Fatalf("create wildcard terminal: %v", err)
	}
	tpl, err := app.Template.CreateTemplate(ctx, &model.BroadcastTemplate{
		Code: "WL-TPL", Name: "Wild Template", Language: "ja", Priority: 80,
		Content: "wild alert", MaxTTL: 300, Status: model.TemplateDraft,
	})
	if err != nil {
		t.Fatalf("create template: %v", err)
	}
	if _, err := app.Template.Activate(ctx, tpl.ID); err != nil {
		t.Fatalf("activate template: %v", err)
	}
	// The drill language differs from the terminal's sole declared entry, so
	// only the wildcard can make this a match.
	d, err := app.Drill.Create(ctx, "WL-DRILL", "Wild Drill", tpl.ID, "ja", 80, nil)
	if err != nil {
		t.Fatalf("create drill: %v", err)
	}
	if _, err := app.Drill.Validate(ctx, d.ID); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if _, err := app.Drill.Launch(ctx, d.ID); err != nil {
		t.Fatalf("launch: %v", err)
	}
	decisions, summary, err := app.Drill.Plan(ctx, d.ID)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if len(decisions) != 1 {
		t.Fatalf("expected 1 decision, got %d", len(decisions))
	}
	if decisions[0].Action != model.ActionDeliver {
		t.Fatalf("expected wildcard terminal to be delivered to, got %s: %s",
			decisions[0].Action, decisions[0].Reason)
	}
	if !decisions[0].LanguageOK {
		t.Fatalf("expected language ok for wildcard terminal: %s", decisions[0].Reason)
	}
	if summary.Delivered != 1 || summary.Skipped != 0 {
		t.Fatalf("expected 1 delivered 0 skipped, got delivered=%d skipped=%d",
			summary.Delivered, summary.Skipped)
	}
}
