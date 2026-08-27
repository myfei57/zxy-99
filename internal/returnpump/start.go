package returnpump

func (m *Manager) Start(code string) error {
	pump, err := m.Pump(code)
	if err != nil {
		return err
	}
	pump.Running = true
	return m.st.PutJSON("returnpump:pump:"+code, pump)
}
