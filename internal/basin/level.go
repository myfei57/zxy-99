package basin

func (m *Manager) SetLevel(code string, level float64) error {
	basin, err := m.Basin(code)
	if err != nil {
		return err
	}
	basin.Level = level
	return m.st.PutJSON("basin:basin:"+code, basin)
}

func (m *Manager) Level(code string) (float64, error) {
	basin, err := m.Basin(code)
	if err != nil {
		return 0, err
	}
	return basin.Level, nil
}

func (m *Manager) LowLevel(code string) (bool, error) {
	basin, err := m.Basin(code)
	if err != nil {
		return false, err
	}
	return basin.Level < 1.0, nil
}
