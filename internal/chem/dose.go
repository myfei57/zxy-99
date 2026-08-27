package chem

import "errors"

func (m *Manager) SetDose(code string, dose float64) error {
	if dose < 0 {
		return errors.New("dose must not be negative")
	}
	doser, err := m.Doser(code)
	if err != nil {
		return err
	}
	doser.Dose = dose
	return m.st.PutJSON("chem:doser:"+code, doser)
}

func (m *Manager) Dose(code string) (float64, error) {
	doser, err := m.Doser(code)
	if err != nil {
		return 0, err
	}
	return doser.Dose, nil
}
