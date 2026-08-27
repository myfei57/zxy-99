package sludge

import "errors"

func (m *Manager) Discharge(code string) error {
	unit, err := m.Unit(code)
	if err != nil {
		return err
	}
	if err := m.requirePumpStopped(unit); err != nil {
		return err
	}
	unit.ValveOpen = true
	unit.Cycle++
	return m.st.PutJSON("sludge:unit:"+code, unit)
}

func (m *Manager) requirePumpStopped(unit DischargeUnit) error {
	if unit.PumpCode == "" {
		return nil
	}
	running, err := m.pumps.IsRunning(unit.PumpCode)
	if err != nil {
		return err
	}
	if running {
		return errors.New("sludge valve refused: return pump still running")
	}
	return nil
}
