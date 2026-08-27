package do

import "wwaeration/internal/blower"

func (m *Manager) ApplyFrequency(tankCode string, freq float64, fans *blower.Blower) error {
	probe, err := m.Probe(tankCode)
	if err != nil {
		return err
	}
	if err := fans.ValidateFrequency(probe.BlowerCode, freq); err != nil {
		return err
	}
	return fans.SetFrequency(probe.BlowerCode, freq)
}
