package clarifier

func (m *Manager) SetBlanket(code string, blanket float64) error {
	clarifier, err := m.Clarifier(code)
	if err != nil {
		return err
	}
	clarifier.SludgeBlanket = blanket
	return m.st.PutJSON("clarifier:clarifier:"+code, clarifier)
}

func (m *Manager) Blanket(code string) (float64, error) {
	clarifier, err := m.Clarifier(code)
	if err != nil {
		return 0, err
	}
	return clarifier.SludgeBlanket, nil
}
