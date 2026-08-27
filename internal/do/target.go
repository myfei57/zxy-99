package do

import (
	"errors"

	"wwaeration/internal/blower"
)

func (m *Manager) SetTarget(tankCode string, value float64, fans *blower.Blower) error {
	probe, err := m.Probe(tankCode)
	if err != nil {
		return err
	}
	protected, err := fans.Protected(probe.BlowerCode)
	if err != nil {
		return err
	}
	if protected || probe.ProtectActive {
		return errors.New("target refused: protective target is active")
	}
	probe.Target = value
	probe.Setpoint = value
	return m.Persist(probe)
}

func (m *Manager) SetProtect(tankCode string, value float64) error {
	probe, err := m.Probe(tankCode)
	if err != nil {
		return err
	}
	probe.Protect = value
	probe.ProtectActive = true
	probe.Target = value
	return m.Persist(probe)
}

func (m *Manager) ReleaseProtect(tankCode string) error {
	probe, err := m.Probe(tankCode)
	if err != nil {
		return err
	}
	probe.ProtectActive = false
	probe.Target = probe.Setpoint
	return m.Persist(probe)
}
