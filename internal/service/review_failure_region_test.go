package service

import (
	"context"
	"reflect"
	"testing"

	"task161-emergencycast/internal/model"
)

func TestReviewReportsOnlyRegionOfFailedTerminal(t *testing.T) {
	app, _ := newTestApp(t)
	ctx := context.Background()
	d := seedStandardDataset(t, app)
	if _, err := app.Drill.Validate(ctx, d.ID); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if _, err := app.Drill.Launch(ctx, d.ID); err != nil {
		t.Fatalf("launch: %v", err)
	}
	if _, err := app.Receipt.Write(ctx, d.ID, 1, model.ReceiptNack, "DEVICE_BUSY", "not available"); err != nil {
		t.Fatalf("write nack: %v", err)
	}
	if _, err := app.Drill.Complete(ctx, d.ID); err != nil {
		t.Fatalf("complete: %v", err)
	}
	r, err := app.Review.Build(ctx, d.ID)
	if err != nil {
		t.Fatalf("build review: %v", err)
	}
	if !reflect.DeepEqual(r.FailedRegions, []string{"T-CITY"}) {
		t.Fatalf("failed regions = %#v, want [T-CITY]", r.FailedRegions)
	}
}
