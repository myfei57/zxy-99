package returnpump

import "errors"

func (m *Manager) SetRate(code string, rate float64) error {
	if rate < 0 || rate > 100 {
		return errors.New("rate must be between 0 and 100")
	}
	pump, err := m.Pump(code)
	if err != nil {
		return err
	}
	pump.Rate = rate
	return m.st.PutJSON("returnpump:pump:"+code, pump)
}

func (m *Manager) Rate(code string) (float64, error) {
	pump, err := m.Pump(code)
	if err != nil {
		return 0, err
	}
	return pump.Rate, nil
}
