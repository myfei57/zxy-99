package returnpump

func (m *Manager) Stop(code string) error {
	pump, err := m.Pump(code)
	if err != nil {
		return err
	}
	if !pump.Running {
		return nil
	}
	pump.Running = false
	return m.st.PutJSON("returnpump:pump:"+code, pump)
}

func (m *Manager) IsRunning(code string) (bool, error) {
	pump, err := m.Pump(code)
	if err != nil {
		return false, err
	}
	return pump.Running, nil
}
