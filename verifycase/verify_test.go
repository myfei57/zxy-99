package verifycase

import (
	"testing"

	"wwaeration/internal/blower"
	"wwaeration/internal/do"
	"wwaeration/internal/store"
)

func TestWwtBlowerBaselineFresh(t *testing.T) {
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
	if err := fans.SetCurve("B1", []blower.Point{{DO: 1.0, Freq: 20}, {DO: 2.0, Freq: 35}, {DO: 4.0, Freq: 50}}); err != nil {
		t.Fatal(err)
	}
	if err := fans.Recalibrate("B1", []blower.Point{{DO: 1.0, Freq: 30}, {DO: 2.0, Freq: 45}, {DO: 4.0, Freq: 60}}); err != nil {
		t.Fatal(err)
	}
	if err := probes.SetSetpoint("T1", 2.0); err != nil {
		t.Fatal(err)
	}
	freq, err := probes.ControlStep("T1", fans)
	if err != nil {
		t.Fatal(err)
	}
	if freq != 45 {
		t.Fatalf("control must follow the recalibrated curve: got %v", freq)
	}
	fan, err := fans.Fan("B1")
	if err != nil {
		t.Fatal(err)
	}
	if fan.Frequency != 45 {
		t.Fatalf("fan frequency must follow the fresh curve: got %v", fan.Frequency)
	}
}
