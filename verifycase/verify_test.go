package verifycase

import (
	"testing"

	"wwaeration/internal/aero"
	"wwaeration/internal/store"
	"wwaeration/internal/valve"
)

func TestWwtValveLatchClear(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	valves := valve.NewManager(st)
	tanks := aero.NewManager(st, valves)
	if _, err := valves.Register("V1", "T1"); err != nil {
		t.Fatal(err)
	}
	if _, err := tanks.Register("T1", "TRAIN", "V1", "B1"); err != nil {
		t.Fatal(err)
	}
	if err := valves.Latch("V1"); err != nil {
		t.Fatal(err)
	}
	if err := tanks.Ramp("T1", 30); err != nil {
		t.Fatal(err)
	}
	latched, err := valves.Latched("V1")
	if err != nil {
		t.Fatal(err)
	}
	if latched {
		t.Fatalf("valve latch must clear before the next ramp")
	}
}
