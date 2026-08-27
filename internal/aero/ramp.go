package aero

import (
	"errors"
	"strconv"
)

func (m *Manager) Ramp(code string, freq float64) error {
	tank, err := m.Tank(code)
	if err != nil {
		return err
	}
	if tank.ValveCode == "" {
		return errors.New("aeration tank has no valve")
	}
	if err := m.valves.Unlatch(tank.ValveCode); err != nil {
		return err
	}
	if err := m.valves.Open(tank.ValveCode); err != nil {
		return err
	}
	tank.State = "aerating"
	if err := m.st.PutJSON("aero:tank:"+code, tank); err != nil {
		return err
	}
	return m.st.Put("aero:freq:"+code, strconv.FormatFloat(freq, 'f', 1, 64))
}
