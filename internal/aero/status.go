package aero

type Status struct {
	Code       string `json:"code"`
	TrainCode  string `json:"trainCode"`
	State      string `json:"state"`
	ValveCode  string `json:"valveCode"`
	BlowerCode string `json:"blowerCode"`
}

func (m *Manager) Status(code string) (Status, error) {
	tank, err := m.Tank(code)
	if err != nil {
		return Status{}, err
	}
	return Status{Code: tank.Code, TrainCode: tank.TrainCode, State: tank.State, ValveCode: tank.ValveCode, BlowerCode: tank.BlowerCode}, nil
}

func (m *Manager) Aerating() []Status {
	statuses := []Status{}
	for _, tank := range m.Tanks() {
		if tank.State == "aerating" {
			statuses = append(statuses, Status{Code: tank.Code, TrainCode: tank.TrainCode, State: tank.State, ValveCode: tank.ValveCode, BlowerCode: tank.BlowerCode})
		}
	}
	return statuses
}
