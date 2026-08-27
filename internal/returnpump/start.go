package returnpump

import "errors"

func (m *Manager) Start(code string) error {
	pump, err := m.Pump(code)
	if err != nil {
		return err
	}
	ok, err := m.basins.InfluentOK(pump.BasinCode)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("return pump refused: influent not confirmed")
	}
	low, err := m.basins.LowLevel(pump.BasinCode)
	if err != nil {
		return err
	}
	if low {
		return errors.New("return pump refused: basin level too low")
	}
	pump.Running = true
	return m.st.PutJSON("returnpump:pump:"+code, pump)
}
