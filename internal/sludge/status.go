package sludge

type Status struct {
	Code          string  `json:"code"`
	BasinCode     string  `json:"basinCode"`
	PumpCode      string  `json:"pumpCode"`
	ValveOpen     bool    `json:"valveOpen"`
	Cycle         int     `json:"cycle"`
	Concentration float64 `json:"concentration"`
}

func (m *Manager) Status(code string) (Status, error) {
	unit, err := m.Unit(code)
	if err != nil {
		return Status{}, err
	}
	return Status{Code: unit.Code, BasinCode: unit.BasinCode, PumpCode: unit.PumpCode, ValveOpen: unit.ValveOpen, Cycle: unit.Cycle, Concentration: unit.Concentration}, nil
}
