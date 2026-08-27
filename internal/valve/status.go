package valve

type Status struct {
	Code     string  `json:"code"`
	TankCode string  `json:"tankCode"`
	Opening  float64 `json:"opening"`
	Target   float64 `json:"target"`
	Open     bool    `json:"open"`
	Latched  bool    `json:"latched"`
}

func (m *Manager) Status(code string) (Status, error) {
	valve, err := m.Valve(code)
	if err != nil {
		return Status{}, err
	}
	return Status{Code: valve.Code, TankCode: valve.TankCode, Opening: valve.Opening, Target: valve.Target, Open: valve.Open, Latched: valve.Latched}, nil
}
