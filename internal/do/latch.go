package do

import "wwaeration/internal/blower"

func (m *Manager) Latch(tankCode string, fans *blower.Blower) error {
	probe, err := m.Probe(tankCode)
	if err != nil {
		return err
	}
	probe.Latched = true
	if err := m.Persist(probe); err != nil {
		return err
	}
	return fans.CapMinimum(probe.BlowerCode)
}

func (m *Manager) ResetLatch(tankCode string, fans *blower.Blower) error {
	probe, err := m.Probe(tankCode)
	if err != nil {
		return err
	}
	if !probe.Latched {
		return nil
	}
	probe.Latched = false
	if err := m.Persist(probe); err != nil {
		return err
	}
	return fans.Release(probe.BlowerCode)
}

func (m *Manager) Latched(tankCode string) (bool, error) {
	probe, err := m.Probe(tankCode)
	if err != nil {
		return false, err
	}
	return probe.Latched, nil
}
