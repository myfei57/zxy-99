package valve

func (m *Manager) Follow(code string, freq float64) error {
	valve, err := m.Valve(code)
	if err != nil {
		return err
	}
	opening := freq * 2
	if opening > 100 {
		opening = 100
	}
	if opening < 0 {
		opening = 0
	}
	valve.Opening = opening
	valve.Target = opening
	valve.Open = opening > 0
	return m.st.PutJSON("valve:valve:"+code, valve)
}
