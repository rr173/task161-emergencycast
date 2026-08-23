package service

import (
	"context"
	"testing"
)

func TestRecoverReturnsPersistedEntityCounts(t *testing.T) {
	app, _ := newTestApp(t)
	seedStandardDataset(t, app)
	counts, err := app.Recover(context.Background())
	if err != nil {
		t.Fatalf("recover: %v", err)
	}
	if counts["regions"] != 2 || counts["terminals"] != 1 || counts["drills"] != 1 {
		t.Fatalf("unexpected recovery counts: %#v", counts)
	}
}
