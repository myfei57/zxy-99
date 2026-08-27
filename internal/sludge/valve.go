package sludge

func (m *Manager) ValveOpen(code string) error {
	unit, err := m.Unit(code)
	if err != nil {
		return err
	}
	if err := m.requirePumpStopped(unit); err != nil {
		return err
	}
	unit.ValveOpen = true
	return m.st.PutJSON("sludge:unit:"+code, unit)
}

func (m *Manager) ValveClose(code string) error {
	unit, err := m.Unit(code)
	if err != nil {
		return err
	}
	unit.ValveOpen = false
	return m.st.PutJSON("sludge:unit:"+code, unit)
}

func (m *Manager) ValveState(code string) (bool, error) {
	unit, err := m.Unit(code)
	if err != nil {
		return false, err
	}
	return unit.ValveOpen, nil
}
