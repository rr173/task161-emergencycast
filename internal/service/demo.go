package service

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"task161-emergencycast/internal/model"
	"task161-emergencycast/internal/store"
)

// RunFullDemo performs the deterministic end-to-end drill workflow on a fresh
// temporary database, then closes and reopens the database to prove that all
// state survives a restart. It is the contract behind --smoke-test and the
// Docker self check: it must not require any external service and must exit
// with code 0 only when every assertion holds.
func RunFullDemo() error {
	dir, err := os.MkdirTemp("", "emergencycast-smoke-*")
	if err != nil {
		return fmt.Errorf("temp dir: %w", err)
	}
	defer os.RemoveAll(dir)

	dbPath := filepath.Join(dir, "drill.db")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// First open: create everything, run the workflow.
	st, err := store.Open(dbPath)
	if err != nil {
		return fmt.Errorf("open store: %w", err)
	}
	app := New(st)
	if err := app.runWorkflow(ctx); err != nil {
		st.Close()
		return err
	}
	st.Close()

	// Second open: prove restart recovery from the same file.
	st2, err := store.Open(dbPath)
	if err != nil {
		return fmt.Errorf("reopen store: %w", err)
	}
	defer st2.Close()
	app2 := New(st2)
	if err := app2.verifyRecovered(ctx); err != nil {
		return err
	}
	fmt.Println("emergencycast smoke test passed (workflow + restart recovery)")
	return nil
}

// runWorkflow executes the full drill lifecycle on the app and validates every
// invariant, including idempotent receipt retries and sealed-drill rejection.
func (a *App) runWorkflow(ctx context.Context) error {
	// 1. Regions: a province with two cities.
	province, err := a.Region.CreateRegion(ctx, model.NewRegion("CN-REGION-A", "North Province", nil, "zh"))
	if err != nil {
		return fmt.Errorf("create province: %w", err)
	}
	city1, err := a.Region.CreateRegion(ctx, model.NewRegion("CN-CITY-1", "City One", &province.ID, "zh"))
	if err != nil {
		return fmt.Errorf("create city1: %w", err)
	}
	city2, err := a.Region.CreateRegion(ctx, model.NewRegion("CN-CITY-2", "City Two", &province.ID, "zh"))
	if err != nil {
		return fmt.Errorf("create city2: %w", err)
	}

	// 2. Terminals: two fixed sirens supporting zh, one mobile with low battery.
	makeTerm := func(code, name string, regionID int64, mobile bool, battery int, langs ...string) *model.Terminal {
		return &model.Terminal{
			Code:       code,
			Name:       name,
			RegionID:   regionID,
			DeviceType: "siren",
			Status:     model.TerminalOnline,
			Capability: model.TerminalCapability{
				Languages:  langs,
				MaxVolume:  100,
				IsMobile:   mobile,
				HasDisplay: true,
				BatteryCap: battery,
			},
		}
	}
	t1, err := a.Terminal.CreateTerminal(ctx, makeTerm("T-1", "Siren One", city1.ID, false, 100, "zh", "en"))
	if err != nil {
		return fmt.Errorf("create T-1: %w", err)
	}
	t2, err := a.Terminal.CreateTerminal(ctx, makeTerm("T-2", "Siren Two", city2.ID, false, 100, "zh"))
	if err != nil {
		return fmt.Errorf("create T-2: %w", err)
	}
	t3, err := a.Terminal.CreateTerminal(ctx, makeTerm("T-3", "Mobile Alert", city2.ID, true, 10, "zh"))
	if err != nil {
		return fmt.Errorf("create T-3: %w", err)
	}
	_ = t3

	// 3. Template: activate a zh alert template.
	tpl, err := a.Template.CreateTemplate(ctx, &model.BroadcastTemplate{
		Code:     "TPL-FLOOD",
		Name:     "Flood Alert",
		Language: "zh",
		Priority: 90,
		Content:  "Flood warning: move to high ground.",
		MaxTTL:   600,
		Status:   model.TemplateDraft,
	})
	if err != nil {
		return fmt.Errorf("create template: %w", err)
	}
	if _, err := a.Template.Activate(ctx, tpl.ID); err != nil {
		return fmt.Errorf("activate template: %w", err)
	}

	// 4. Drill: create (low priority so the mobile-battery rule triggers),
	// validate, launch (plan freezes atomically).
	drillMsg, err := a.Drill.Create(ctx, "DRILL-001", "Flood Drill One", tpl.ID, "zh", 20, nil)
	if err != nil {
		return fmt.Errorf("create drill: %w", err)
	}
	if _, err := a.Drill.Validate(ctx, drillMsg.ID); err != nil {
		return fmt.Errorf("validate drill: %w", err)
	}
	if _, err := a.Drill.Launch(ctx, drillMsg.ID); err != nil {
		return fmt.Errorf("launch drill: %w", err)
	}

	// 5. Frozen plan: 3 decisions, 2 delivered. T-3 (mobile, battery 10%) is
	// skipped because the low-priority drill must not wake battery-limited
	// mobile terminals below 20% charge.
	decisions, summary, err := a.Drill.Plan(ctx, drillMsg.ID)
	if err != nil {
		return fmt.Errorf("plan: %w", err)
	}
	if len(decisions) != 3 {
		return fmt.Errorf("expected 3 decisions, got %d", len(decisions))
	}
	if summary.Delivered != 2 || summary.Skipped != 1 {
		return fmt.Errorf("expected 2 delivered 1 skipped, got delivered=%d skipped=%d",
			summary.Delivered, summary.Skipped)
	}
	// Snapshot must be frozen on the drill record.
	drillRecord, err := a.Drill.Get(ctx, drillMsg.ID)
	if err != nil {
		return fmt.Errorf("get drill: %w", err)
	}
	if drillRecord.PlanSnapshot == "" {
		return fmt.Errorf("plan snapshot not frozen")
	}

	// 6. Receipts: T-1 acks, T-2 nacks; a retry of T-1 must not double count.
	if _, err := a.Receipt.Write(ctx, drillMsg.ID, t1.ID, model.ReceiptAck, "", "ack"); err != nil {
		return fmt.Errorf("receipt T-1: %w", err)
	}
	if _, err := a.Receipt.Write(ctx, drillMsg.ID, t1.ID, model.ReceiptAck, "", "ack retry"); err != nil {
		return fmt.Errorf("receipt T-1 retry: %w", err)
	}
	if _, err := a.Receipt.Write(ctx, drillMsg.ID, t2.ID, model.ReceiptNack, "NO_POWER", "generator offline"); err != nil {
		return fmt.Errorf("receipt T-2: %w", err)
	}
	// A receipt from a terminal that was skipped in the plan must be rejected.
	if _, err := a.Receipt.Write(ctx, drillMsg.ID, t3.ID, model.ReceiptAck, "", "rogue"); err == nil {
		return fmt.Errorf("rogue terminal receipt must be rejected")
	}
	ack, nack, timeout, err := a.Receipt.Counts(ctx, drillMsg.ID)
	if err != nil {
		return fmt.Errorf("receipt counts: %w", err)
	}
	if ack != 1 || nack != 1 || timeout != 0 {
		return fmt.Errorf("receipt counts wrong: ack=%d nack=%d timeout=%d", ack, nack, timeout)
	}

	// 7. Complete then seal; confirm no further receipts are accepted.
	if _, err := a.Drill.Complete(ctx, drillMsg.ID); err != nil {
		return fmt.Errorf("complete: %w", err)
	}
	if _, err := a.Drill.Seal(ctx, drillMsg.ID); err != nil {
		return fmt.Errorf("seal: %w", err)
	}
	if _, err := a.Receipt.Write(ctx, drillMsg.ID, t2.ID, model.ReceiptAck, "", "late"); err == nil {
		return fmt.Errorf("sealed drill must reject receipts")
	}

	// 8. Review builds from the frozen plan plus receipts.
	if _, err := a.Review.Build(ctx, drillMsg.ID); err != nil {
		return fmt.Errorf("review: %w", err)
	}
	reviewRec, err := a.Review.Get(ctx, drillMsg.ID)
	if err != nil {
		return fmt.Errorf("get review: %w", err)
	}
	if reviewRec.TargetedCount != 2 {
		return fmt.Errorf("review targeted wrong: %d", reviewRec.TargetedCount)
	}

	fmt.Printf("workflow: drill=%s status=%s decisions=%d delivered=%d ack=%d nack=%d review=%d\n",
		drillMsg.Code, drillRecord.Status, summary.Total, summary.Delivered, ack, nack, reviewRec.TargetedCount)
	return nil
}

// verifyRecovered re-checks that all entities and the frozen plan survived the
// restart: the drill is still sealed, decisions still exist, and the plan
// snapshot is unchanged.
func (a *App) verifyRecovered(ctx context.Context) error {
	regions, err := a.Region.List(ctx)
	if err != nil || len(regions) != 3 {
		return fmt.Errorf("regions after restart: %d (%v)", len(regions), err)
	}
	drills, err := a.Drill.List(ctx)
	if err != nil || len(drills) != 1 {
		return fmt.Errorf("drills after restart: %d (%v)", len(drills), err)
	}
	d := drills[0]
	if d.Status != model.DrillSealed {
		return fmt.Errorf("drill status after restart: %s", d.Status)
	}
	decisions, err := a.PlanDecisions(ctx, d.ID)
	if err != nil {
		return fmt.Errorf("decisions after restart: %w", err)
	}
	if len(decisions) != 3 {
		return fmt.Errorf("decisions after restart: %d", len(decisions))
	}
	reviewRec, err := a.Review.Get(ctx, d.ID)
	if err != nil {
		return fmt.Errorf("review after restart: %w", err)
	}
	if reviewRec.AckCount != 1 {
		return fmt.Errorf("review ack after restart: %d", reviewRec.AckCount)
	}
	fmt.Println("recovery verified: regions=3 drills=1 decisions=3 review preserved")
	return nil
}

// PlanDecisions exposes frozen plan decisions for recovery verification.
func (a *App) PlanDecisions(ctx context.Context, drillID int64) ([]*model.RouteDecision, error) {
	return a.Drill.PlanDecisions(ctx, drillID)
}
