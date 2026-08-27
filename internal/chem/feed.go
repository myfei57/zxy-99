package chem

func (m *Manager) Feed(code string) error {
	doser, err := m.Doser(code)
	if err != nil {
		return err
	}
	doser.PumpRunning = true
	return m.st.PutJSON("chem:doser:"+code, doser)
}
