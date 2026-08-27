package do

func (m *Manager) SetSetpoint(tankCode string, value float64) error {
	probe, err := m.Probe(tankCode)
	if err != nil {
		return err
	}
	probe.Setpoint = value
	if !probe.ProtectActive {
		probe.Target = value
	}
	return m.Persist(probe)
}
