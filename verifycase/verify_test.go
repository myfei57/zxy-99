package verifycase

import (
	"testing"

	"wwaeration/internal/blower"
	"wwaeration/internal/do"
	"wwaeration/internal/store"
)

func TestWwtBlowerAfterDoDurable(t *testing.T) {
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
	if err := fans.Ramp("B1", 30); err == nil {
		t.Fatalf("ramp must refuse before the DO reading is durable")
	}
	if _, err := probes.StartAeration("T1", 2.1, fans); err != nil {
		t.Fatalf("start aeration failed: %v", err)
	}
	if err := fans.Ramp("B1", 35); err != nil {
		t.Fatalf("ramp must run after the DO reading is durable: %v", err)
	}
}
