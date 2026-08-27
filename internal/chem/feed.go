package chem

import "errors"

func (m *Manager) Feed(code string) error {
	doser, err := m.Doser(code)
	if err != nil {
		return err
	}
	running, err := m.basins.MixerRunning(doser.BasinCode)
	if err != nil {
		return err
	}
	if !running {
		return errors.New("feed refused: mixer is not running")
	}
	doser.PumpRunning = true
	return m.st.PutJSON("chem:doser:"+code, doser)
}
