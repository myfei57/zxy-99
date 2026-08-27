package do

type Status struct {
	TankCode   string  `json:"tankCode"`
	Current    float64 `json:"current"`
	Setpoint   float64 `json:"setpoint"`
	Target     float64 `json:"target"`
	Protect    float64 `json:"protect"`
	Protecting bool    `json:"protecting"`
	Latched    bool    `json:"latched"`
}

func (m *Manager) Status(tankCode string) (Status, error) {
	probe, err := m.Probe(tankCode)
	if err != nil {
		return Status{}, err
	}
	return Status{
		TankCode:   probe.TankCode,
		Current:    probe.Current,
		Setpoint:   probe.Setpoint,
		Target:     probe.Target,
		Protect:    probe.Protect,
		Protecting: probe.ProtectActive,
		Latched:    probe.Latched,
	}, nil
}
