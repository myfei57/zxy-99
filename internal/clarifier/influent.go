package clarifier

func (m *Manager) ReportInfluent(code string, rate float64) error {
	clarifier, err := m.Clarifier(code)
	if err != nil {
		return err
	}
	clarifier.InfluentRate = rate
	return m.st.PutJSON("clarifier:clarifier:"+code, clarifier)
}

func (m *Manager) InfluentRate(code string) (float64, error) {
	clarifier, err := m.Clarifier(code)
	if err != nil {
		return 0, err
	}
	return clarifier.InfluentRate, nil
}
