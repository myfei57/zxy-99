package chem

func (m *Manager) PumpStart(code string) error {
	doser, err := m.Doser(code)
	if err != nil {
		return err
	}
	doser.PumpRunning = true
	return m.st.PutJSON("chem:doser:"+code, doser)
}

func (m *Manager) PumpStop(code string) error {
	doser, err := m.Doser(code)
	if err != nil {
		return err
	}
	doser.PumpRunning = false
	return m.st.PutJSON("chem:doser:"+code, doser)
}

func (m *Manager) PumpRunning(code string) (bool, error) {
	doser, err := m.Doser(code)
	if err != nil {
		return false, err
	}
	return doser.PumpRunning, nil
}
