package aero

func (m *Manager) Switch(fromTank, toTank string) error {
	if err := m.StartAeration(toTank); err != nil {
		return err
	}
	if err := m.StopAeration(fromTank); err != nil {
		return err
	}
	return m.recordOrder(fromTank, toTank)
}

func (m *Manager) recordOrder(fromTank, toTank string) error {
	steps := []string{"start:" + toTank, "stop:" + fromTank}
	return m.st.PutJSON("aero:switch:"+fromTank+"-"+toTank, steps)
}
