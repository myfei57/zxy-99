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
		return errors.New("return pump start refused: influent not confirmed")
	}
	pump.Running = true
	return m.st.PutJSON("returnpump:pump:"+code, pump)
}
