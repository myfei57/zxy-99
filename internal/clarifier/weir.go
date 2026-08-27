package clarifier

import "errors"

func (m *Manager) SetWeir(code string, weir float64) error {
	if weir <= 0 {
		return errors.New("weir height must be positive")
	}
	clarifier, err := m.Clarifier(code)
	if err != nil {
		return err
	}
	clarifier.Weir = weir
	return m.st.PutJSON("clarifier:clarifier:"+code, clarifier)
}

func (m *Manager) Weir(code string) (float64, error) {
	clarifier, err := m.Clarifier(code)
	if err != nil {
		return 0, err
	}
	return clarifier.Weir, nil
}
