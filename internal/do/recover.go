package do

import "wwaeration/internal/blower"

func (m *Manager) Recover(tankCode string, fans *blower.Blower) error {
	return m.ResetLatch(tankCode, fans)
}
