package basin

func (m *Manager) SetState(code, state string) error {
	basin, err := m.Basin(code)
	if err != nil {
		return err
	}
	basin.State = state
	return m.st.PutJSON("basin:basin:"+code, basin)
}

func (m *Manager) State(code string) (string, error) {
	basin, err := m.Basin(code)
	if err != nil {
		return "", err
	}
	return basin.State, nil
}
