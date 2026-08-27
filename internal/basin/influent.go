package basin

func (m *Manager) ConfirmInfluent(code string) error {
	basin, err := m.Basin(code)
	if err != nil {
		return err
	}
	basin.InfluentOK = true
	basin.State = "running"
	return m.st.PutJSON("basin:basin:"+code, basin)
}

func (m *Manager) InfluentOK(code string) (bool, error) {
	basin, err := m.Basin(code)
	if err != nil {
		return false, err
	}
	return basin.InfluentOK, nil
}
