package verifycase

import (
	"testing"

	"wwaeration/internal/blower"
	"wwaeration/internal/do"
	"wwaeration/internal/store"
)

func TestWwtDoCommandConflict(t *testing.T) {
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
	if err := probes.SetProtect("T1", 1.2); err != nil {
		t.Fatal(err)
	}
	if err := fans.Protect("B1", 1.2); err != nil {
		t.Fatal(err)
	}
	if err := probes.SetTarget("T1", 2.0, fans); err == nil {
		t.Fatalf("SCADA setpoint must not override the protective target")
	}
	probe, err := probes.Probe("T1")
	if err != nil {
		t.Fatal(err)
	}
	if probe.Target != 1.2 {
		t.Fatalf("protective target must win: got %v", probe.Target)
	}
}
