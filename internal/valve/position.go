package valve

import "errors"

func (m *Manager) SetOpening(code string, opening float64) error {
	if opening < 0 || opening > 100 {
		return errors.New("opening must be between 0 and 100")
	}
	valve, err := m.Valve(code)
	if err != nil {
		return err
	}
	valve.Opening = opening
	valve.Target = opening
	valve.Open = opening > 0
	return m.st.PutJSON("valve:valve:"+code, valve)
}

func (m *Manager) Position(code string) (float64, error) {
	valve, err := m.Valve(code)
	if err != nil {
		return 0, err
	}
	return valve.Opening, nil
}
