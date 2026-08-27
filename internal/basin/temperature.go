package basin

func (m *Manager) SetTemperature(code string, value float64) error {
	basin, err := m.Basin(code)
	if err != nil {
		return err
	}
	basin.Temperature = value
	return m.st.PutJSON("basin:basin:"+code, basin)
}

func (m *Manager) Temperature(code string) (float64, error) {
	basin, err := m.Basin(code)
	if err != nil {
		return 0, err
	}
	return basin.Temperature, nil
}
