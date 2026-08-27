package do

import "wwaeration/internal/blower"

func (m *Manager) ControlStep(tankCode string, fans *blower.Blower) (float64, error) {
	probe, err := m.Probe(tankCode)
	if err != nil {
		return 0, err
	}
	fan, err := fans.Fan(probe.BlowerCode)
	if err != nil {
		return 0, err
	}
	freq := fan.Frequency
	if err := fans.Ramp(probe.BlowerCode, freq); err != nil {
		return 0, err
	}
	return freq, nil
}
