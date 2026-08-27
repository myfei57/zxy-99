package do

import "wwaeration/internal/blower"

func (m *Manager) ControlStep(tankCode string, fans *blower.Blower) (float64, error) {
	probe, err := m.Probe(tankCode)
	if err != nil {
		return 0, err
	}
	freq, err := fans.FrequencyForDO(probe.BlowerCode, probe.Target)
	if err != nil {
		return 0, err
	}
	if _, err := fans.Airflow(probe.BlowerCode, freq); err != nil {
		return 0, err
	}
	if err := fans.Ramp(probe.BlowerCode, freq); err != nil {
		return 0, err
	}
	return freq, nil
}
