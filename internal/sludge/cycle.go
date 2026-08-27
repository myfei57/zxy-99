package sludge

func (m *Manager) CycleStart(code string) error {
	unit, err := m.Unit(code)
	if err != nil {
		return err
	}
	unit.Cycle++
	return m.st.PutJSON("sludge:unit:"+code, unit)
}

func (m *Manager) CycleCount(code string) (int, error) {
	unit, err := m.Unit(code)
	if err != nil {
		return 0, err
	}
	return unit.Cycle, nil
}
