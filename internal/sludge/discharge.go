package sludge

func (m *Manager) Discharge(code string) error {
	unit, err := m.Unit(code)
	if err != nil {
		return err
	}
	unit.ValveOpen = true
	unit.Cycle++
	return m.st.PutJSON("sludge:unit:"+code, unit)
}
