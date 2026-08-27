package verifycase

import (
	"testing"

	"wwaeration/internal/basin"
	"wwaeration/internal/chem"
	"wwaeration/internal/store"
)

func TestWwtChemAfterMixer(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	basins := basin.NewManager(st)
	dosers := chem.NewManager(st, basins)
	if _, err := basins.Register("BASIN-1", "TRAIN"); err != nil {
		t.Fatal(err)
	}
	if _, err := dosers.Register("C1", "BASIN-1", "carbon"); err != nil {
		t.Fatal(err)
	}
	if err := dosers.Feed("C1"); err == nil {
		t.Fatalf("feed must refuse before the mixer runs")
	}
	if err := basins.MixerStart("BASIN-1"); err != nil {
		t.Fatal(err)
	}
	if err := dosers.Feed("C1"); err != nil {
		t.Fatalf("feed must run after the mixer starts: %v", err)
	}
}
