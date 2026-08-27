package do

func (m *Manager) Calibrate(tankCode string, zero, span float64) error {
	probe, err := m.Probe(tankCode)
	if err != nil {
		return err
	}
	probe.Current = zero
	if span <= 0 {
		probe.Target = probe.Setpoint
	}
	return m.Persist(probe)
}
