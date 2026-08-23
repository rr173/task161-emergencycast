package service

import (
	"context"
	"path/filepath"
	"testing"

	"task161-emergencycast/internal/model"
	"task161-emergencycast/internal/store"
)

// newTestApp opens a fresh temp database and returns the app plus cleanup.
func newTestApp(t *testing.T) (*App, string) {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	st, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	return New(st), dbPath
}

// seedStandardDataset creates the same topology as the smoke demo but with a
// unique drill code so tests are isolated.
func seedStandardDataset(t *testing.T, app *App) *model.DrillMessage {
	t.Helper()
	ctx := context.Background()
	province, err := app.Region.CreateRegion(ctx, model.NewRegion("T-REGION", "Test Province", nil, "zh"))
	if err != nil {
		t.Fatalf("create province: %v", err)
	}
	city, err := app.Region.CreateRegion(ctx, model.NewRegion("T-CITY", "Test City", &province.ID, "zh"))
	if err != nil {
		t.Fatalf("create city: %v", err)
	}
	if _, err := app.Terminal.CreateTerminal(ctx, &model.Terminal{
		Code: "TT-1", Name: "Test Siren", RegionID: city.ID, DeviceType: "siren",
		Status: model.TerminalOnline,
		Capability: model.TerminalCapability{Languages: []string{"zh"}, MaxVolume: 100, HasDisplay: true, BatteryCap: 100},
	}); err != nil {
		t.Fatalf("create terminal: %v", err)
	}
	tpl, err := app.Template.CreateTemplate(ctx, &model.BroadcastTemplate{
		Code: "TT-TPL", Name: "Test Template", Language: "zh", Priority: 80,
		Content: "test alert", MaxTTL: 300, Status: model.TemplateDraft,
	})
	if err != nil {
		t.Fatalf("create template: %v", err)
	}
	if _, err := app.Template.Activate(ctx, tpl.ID); err != nil {
		t.Fatalf("activate template: %v", err)
	}
	d, err := app.Drill.Create(ctx, "TT-DRILL", "Test Drill", tpl.ID, "zh", 80, nil)
	if err != nil {
		t.Fatalf("create drill: %v", err)
	}
	return d
}

func TestDrillLifecycle(t *testing.T) {
	app, _ := newTestApp(t)
	ctx := context.Background()
	d := seedStandardDataset(t, app)

	if d.Status != model.DrillDraft {
		t.Fatalf("expected draft, got %s", d.Status)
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
	if len(decisions) != 1 {
		t.Fatalf("expected 1 decision, got %d", len(decisions))
	}
	if decisions[0].Action != model.ActionDeliver {
		t.Fatalf("expected deliver, got %s", decisions[0].Action)
	}
}

func TestReceiptIdempotency(t *testing.T) {
	app, _ := newTestApp(t)
	ctx := context.Background()
	d := seedStandardDataset(t, app)
	if _, err := app.Drill.Validate(ctx, d.ID); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if _, err := app.Drill.Launch(ctx, d.ID); err != nil {
		t.Fatalf("launch: %v", err)
	}
	// The terminal id is 1 in the fresh dataset.
	if _, err := app.Receipt.Write(ctx, d.ID, 1, model.ReceiptAck, "", "first"); err != nil {
		t.Fatalf("first receipt: %v", err)
	}
	if _, err := app.Receipt.Write(ctx, d.ID, 1, model.ReceiptAck, "", "retry"); err != nil {
		t.Fatalf("retry receipt: %v", err)
	}
	ack, nack, timeout, err := app.Receipt.Counts(ctx, d.ID)
	if err != nil {
		t.Fatalf("counts: %v", err)
	}
	if ack != 1 || nack != 0 || timeout != 0 {
		t.Fatalf("expected ack=1 nack=0 timeout=0, got ack=%d nack=%d timeout=%d", ack, nack, timeout)
	}
}

func TestSealedDrillRejectsReceipts(t *testing.T) {
	app, _ := newTestApp(t)
	ctx := context.Background()
	d := seedStandardDataset(t, app)
	if _, err := app.Drill.Validate(ctx, d.ID); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if _, err := app.Drill.Launch(ctx, d.ID); err != nil {
		t.Fatalf("launch: %v", err)
	}
	if _, err := app.Drill.Complete(ctx, d.ID); err != nil {
		t.Fatalf("complete: %v", err)
	}
	if _, err := app.Drill.Seal(ctx, d.ID); err != nil {
		t.Fatalf("seal: %v", err)
	}
	if _, err := app.Receipt.Write(ctx, d.ID, 1, model.ReceiptAck, "", "late"); err == nil {
		t.Fatal("expected sealed drill to reject receipts")
	}
}

func TestInvalidTransitionRejected(t *testing.T) {
	app, _ := newTestApp(t)
	ctx := context.Background()
	d := seedStandardDataset(t, app)
	// Draft -> sealed must be rejected.
	if _, err := app.Drill.Seal(ctx, d.ID); err == nil {
		t.Fatal("expected draft->sealed transition to fail")
	}
}

func TestRogueTerminalReceiptRejected(t *testing.T) {
	app, _ := newTestApp(t)
	ctx := context.Background()
	d := seedStandardDataset(t, app)
	if _, err := app.Drill.Validate(ctx, d.ID); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if _, err := app.Drill.Launch(ctx, d.ID); err != nil {
		t.Fatalf("launch: %v", err)
	}
	// Terminal 99 was never in the plan.
	if _, err := app.Receipt.Write(ctx, d.ID, 99, model.ReceiptAck, "", "rogue"); err == nil {
		t.Fatal("expected rogue terminal receipt to fail")
	}
}

func TestPersistenceAcrossReopen(t *testing.T) {
	app, dbPath := newTestApp(t)
	ctx := context.Background()
	d := seedStandardDataset(t, app)
	if _, err := app.Drill.Validate(ctx, d.ID); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if _, err := app.Drill.Launch(ctx, d.ID); err != nil {
		t.Fatalf("launch: %v", err)
	}
	if _, err := app.Drill.Complete(ctx, d.ID); err != nil {
		t.Fatalf("complete: %v", err)
	}
	if _, err := app.Drill.Seal(ctx, d.ID); err != nil {
		t.Fatalf("seal: %v", err)
	}
	app.Store.Close()

	// Reopen the same file: state must survive.
	st2, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer st2.Close()
	app2 := New(st2)
	drills, err := app2.Drill.List(ctx)
	if err != nil {
		t.Fatalf("list after reopen: %v", err)
	}
	if len(drills) != 1 {
		t.Fatalf("expected 1 drill after reopen, got %d", len(drills))
	}
	if drills[0].Status != model.DrillSealed {
		t.Fatalf("expected sealed after reopen, got %s", drills[0].Status)
	}
}
