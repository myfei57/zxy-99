package chem

func (m *Manager) Sequence(code string) ([]string, error) {
	doser, err := m.Doser(code)
	if err != nil {
		return nil, err
	}
	running, err := m.basins.MixerRunning(doser.BasinCode)
	if err != nil {
		return nil, err
	}
	if !running {
		return []string{"mixer-start", "feed"}, nil
	}
	return []string{"feed"}, nil
}
