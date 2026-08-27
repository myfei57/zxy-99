package sludge

import "errors"

func (m *Manager) Discharge(code string) error {
	unit, err := m.Unit(code)
	if err != nil {
		return err
	}
	running, err := m.pumps.IsRunning(unit.PumpCode)
	if err != nil {
		return err
	}
	if running {
		return errors.New("discharge refused: return pump is still running")
	}
	unit.ValveOpen = true
	unit.Cycle++
	return m.st.PutJSON("sludge:unit:"+code, unit)
}
