package verifycase

import (
	"testing"

	"wwaeration/internal/blower"
	"wwaeration/internal/do"
	"wwaeration/internal/store"
)

func TestWwtFreqRollback(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	fans := blower.NewBlower(st)
	probes := do.NewManager(st)
	if _, err := fans.Register("B1", 10, 50, 12); err != nil {
		t.Fatal(err)
	}
	if _, err := probes.RegisterProbe("T1", "B1"); err != nil {
		t.Fatal(err)
	}
	if err := fans.SetFrequency("B1", 30); err != nil {
		t.Fatal(err)
	}
	if err := probes.ApplyFrequency("T1", 85, fans); err == nil {
		t.Fatalf("out-of-range frequency must be rejected")
	}
	fan, err := fans.Fan("B1")
	if err != nil {
		t.Fatal(err)
	}
	if fan.Frequency != 30 {
		t.Fatalf("frequency must stay at the previous value after a failed update: got %v", fan.Frequency)
	}
}
