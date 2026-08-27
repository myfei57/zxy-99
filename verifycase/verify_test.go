package verifycase

import (
	"testing"

	"wwaeration/internal/blower"
	"wwaeration/internal/do"
	"wwaeration/internal/store"
)

func TestWwtDoLatchReset(t *testing.T) {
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
	if err := probes.Latch("T1", fans); err != nil {
		t.Fatal(err)
	}
	if err := probes.Recover("T1", fans); err != nil {
		t.Fatal(err)
	}
	latched, err := probes.Latched("T1")
	if err != nil {
		t.Fatal(err)
	}
	if latched {
		t.Fatalf("DO latch must reset when the reading recovers")
	}
	fan, err := fans.Fan("B1")
	if err != nil {
		t.Fatal(err)
	}
	if fan.Latched {
		t.Fatalf("blower cap must clear when the DO latch resets")
	}
}
