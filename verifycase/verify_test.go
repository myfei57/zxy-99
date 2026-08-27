package verifycase

import (
	"testing"

	"wwaeration/internal/basin"
	"wwaeration/internal/returnpump"
	"wwaeration/internal/store"
)

func TestWwtReturnAfterInfluent(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	basins := basin.NewManager(st)
	pumps := returnpump.NewManager(st, basins)
	if _, err := basins.Register("BASIN-1", "TRAIN"); err != nil {
		t.Fatal(err)
	}
	if _, err := pumps.Register("P1", "BASIN-1"); err != nil {
		t.Fatal(err)
	}
	if err := pumps.Start("P1"); err == nil {
		t.Fatalf("return pump must refuse before the influent is confirmed")
	}
	if err := basins.ConfirmInfluent("BASIN-1"); err != nil {
		t.Fatal(err)
	}
	if err := basins.SetLevel("BASIN-1", 3.0); err != nil {
		t.Fatal(err)
	}
	if err := pumps.Start("P1"); err != nil {
		t.Fatalf("return pump must start after the influent is established: %v", err)
	}
}
