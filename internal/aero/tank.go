package aero

func (m *Manager) StartAeration(code string) error {
	tank, err := m.Tank(code)
	if err != nil {
		return err
	}
	if tank.State == "aerating" {
		return nil
	}
	if tank.ValveCode != "" {
		if err := m.valves.Open(tank.ValveCode); err != nil {
			return err
		}
	}
	tank.State = "aerating"
	return m.st.PutJSON("aero:tank:"+code, tank)
}

func (m *Manager) StopAeration(code string) error {
	tank, err := m.Tank(code)
	if err != nil {
		return err
	}
	if tank.State == "idle" {
		return nil
	}
	if tank.ValveCode != "" {
		if err := m.valves.Close(tank.ValveCode); err != nil {
			return err
		}
	}
	tank.State = "idle"
	return m.st.PutJSON("aero:tank:"+code, tank)
}
