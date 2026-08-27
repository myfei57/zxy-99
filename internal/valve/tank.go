package valve

func (m *Manager) Open(code string) error {
	valve, err := m.Valve(code)
	if err != nil {
		return err
	}
	valve.Open = true
	valve.Opening = 100
	valve.Target = 100
	return m.st.PutJSON("valve:valve:"+code, valve)
}

func (m *Manager) Close(code string) error {
	valve, err := m.Valve(code)
	if err != nil {
		return err
	}
	valve.Open = false
	valve.Opening = 0
	valve.Target = 0
	return m.st.PutJSON("valve:valve:"+code, valve)
}
