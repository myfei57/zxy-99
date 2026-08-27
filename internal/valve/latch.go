package valve

func (m *Manager) Latch(code string) error {
	valve, err := m.Valve(code)
	if err != nil {
		return err
	}
	valve.Latched = true
	return m.st.PutJSON("valve:valve:"+code, valve)
}

func (m *Manager) Unlatch(code string) error {
	valve, err := m.Valve(code)
	if err != nil {
		return err
	}
	if !valve.Latched {
		return nil
	}
	valve.Latched = false
	return m.st.PutJSON("valve:valve:"+code, valve)
}

func (m *Manager) Latched(code string) (bool, error) {
	valve, err := m.Valve(code)
	if err != nil {
		return false, err
	}
	return valve.Latched, nil
}
