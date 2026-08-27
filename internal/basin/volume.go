package basin

func (m *Manager) SetVolume(code string, volume float64) error {
	basin, err := m.Basin(code)
	if err != nil {
		return err
	}
	basin.Volume = volume
	return m.st.PutJSON("basin:basin:"+code, basin)
}

func (m *Manager) Volume(code string) (float64, error) {
	basin, err := m.Basin(code)
	if err != nil {
		return 0, err
	}
	return basin.Volume, nil
}
