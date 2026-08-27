package basin

type Status struct {
	Code         string  `json:"code"`
	TrainCode    string  `json:"trainCode"`
	State        string  `json:"state"`
	Level        float64 `json:"level"`
	Volume       float64 `json:"volume"`
	Temperature  float64 `json:"temperature"`
	InfluentOK   bool    `json:"influentOk"`
	MixerRunning bool    `json:"mixerRunning"`
}

func (m *Manager) Status(code string) (Status, error) {
	basin, err := m.Basin(code)
	if err != nil {
		return Status{}, err
	}
	return Status{
		Code:         basin.Code,
		TrainCode:    basin.TrainCode,
		State:        basin.State,
		Level:        basin.Level,
		Volume:       basin.Volume,
		Temperature:  basin.Temperature,
		InfluentOK:   basin.InfluentOK,
		MixerRunning: basin.MixerRunning,
	}, nil
}
