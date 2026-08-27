package chem

type Status struct {
	Code        string  `json:"code"`
	BasinCode   string  `json:"basinCode"`
	Kind        string  `json:"kind"`
	FeedRate    float64 `json:"feedRate"`
	Dose        float64 `json:"dose"`
	PumpRunning bool    `json:"pumpRunning"`
}

func (m *Manager) Status(code string) (Status, error) {
	doser, err := m.Doser(code)
	if err != nil {
		return Status{}, err
	}
	return Status{
		Code:        doser.Code,
		BasinCode:   doser.BasinCode,
		Kind:        doser.Kind,
		FeedRate:    doser.FeedRate,
		Dose:        doser.Dose,
		PumpRunning: doser.PumpRunning,
	}, nil
}
