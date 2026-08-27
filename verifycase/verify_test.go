package verifycase

import (
	"testing"

	"wwaeration/internal/basin"
	"wwaeration/internal/returnpump"
	"wwaeration/internal/sludge"
	"wwaeration/internal/store"
)

func TestWwtSludgeAfterReturnStop(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	basins := basin.NewManager(st)
	pumps := returnpump.NewManager(st, basins)
	sludgeM := sludge.NewManager(st, pumps)
	if _, err := basins.Register("BASIN-1", "TRAIN"); err != nil {
		t.Fatal(err)
	}
	if _, err := pumps.Register("P1", "BASIN-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := sludgeM.Register("S1", "BASIN-1", "P1"); err != nil {
		t.Fatal(err)
	}
	if err := basins.ConfirmInfluent("BASIN-1"); err != nil {
		t.Fatal(err)
	}
	if err := basins.SetLevel("BASIN-1", 3.0); err != nil {
		t.Fatal(err)
	}
	if err := pumps.Start("P1"); err != nil {
		t.Fatal(err)
	}
	if err := sludgeM.Discharge("S1"); err == nil {
		t.Fatalf("discharge must refuse while the return pump still runs")
	}
	if err := pumps.Stop("P1"); err != nil {
		t.Fatal(err)
	}
	if err := sludgeM.Discharge("S1"); err != nil {
		t.Fatalf("discharge must run after the return pump stops: %v", err)
	}
}
