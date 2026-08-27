package basin

func (m *Manager) MixerStart(code string) error {
	basin, err := m.Basin(code)
	if err != nil {
		return err
	}
	basin.MixerRunning = true
	return m.st.PutJSON("basin:basin:"+code, basin)
}

func (m *Manager) MixerStop(code string) error {
	basin, err := m.Basin(code)
	if err != nil {
		return err
	}
	basin.MixerRunning = false
	return m.st.PutJSON("basin:basin:"+code, basin)
}

func (m *Manager) MixerRunning(code string) (bool, error) {
	basin, err := m.Basin(code)
	if err != nil {
		return false, err
	}
	return basin.MixerRunning, nil
}
