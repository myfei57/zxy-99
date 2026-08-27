package clarifier

type Status struct {
	Code          string  `json:"code"`
	TrainCode     string  `json:"trainCode"`
	Level         float64 `json:"level"`
	InfluentRate  float64 `json:"influentRate"`
	SludgeBlanket float64 `json:"sludgeBlanket"`
	Weir          float64 `json:"weir"`
	OverflowRisk  bool    `json:"overflowRisk"`
}

func (m *Manager) Status(code string) (Status, error) {
	clarifier, err := m.Clarifier(code)
	if err != nil {
		return Status{}, err
	}
	risk, err := m.OverflowRisk(code)
	if err != nil {
		return Status{}, err
	}
	return Status{
		Code:          clarifier.Code,
		TrainCode:     clarifier.TrainCode,
		Level:         clarifier.Level,
		InfluentRate:  clarifier.InfluentRate,
		SludgeBlanket: clarifier.SludgeBlanket,
		Weir:          clarifier.Weir,
		OverflowRisk:  risk,
	}, nil
}
