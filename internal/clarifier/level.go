package clarifier

func (m *Manager) SetLevel(code string, level float64) error {
	clarifier, err := m.Clarifier(code)
	if err != nil {
		return err
	}
	clarifier.Level = level
	return m.st.PutJSON("clarifier:clarifier:"+code, clarifier)
}

func (m *Manager) Level(code string) (float64, error) {
	clarifier, err := m.Clarifier(code)
	if err != nil {
		return 0, err
	}
	return clarifier.Level, nil
}

func (m *Manager) OverflowRisk(code string) (bool, error) {
	clarifier, err := m.Clarifier(code)
	if err != nil {
		return false, err
	}
	return clarifier.Level >= clarifier.Weir, nil
}
