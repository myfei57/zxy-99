package returnpump

type Status struct {
	Code      string  `json:"code"`
	BasinCode string  `json:"basinCode"`
	Running   bool    `json:"running"`
	Rate      float64 `json:"rate"`
}

func (m *Manager) Status(code string) (Status, error) {
	pump, err := m.Pump(code)
	if err != nil {
		return Status{}, err
	}
	return Status{Code: pump.Code, BasinCode: pump.BasinCode, Running: pump.Running, Rate: pump.Rate}, nil
}
