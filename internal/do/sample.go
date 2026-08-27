package do

import "wwaeration/internal/blower"

func (m *Manager) Sample(tankCode string, reading float64) (Probe, error) {
	probe, err := m.Probe(tankCode)
	if err != nil {
		return Probe{}, err
	}
	probe.Current = reading
	if err := m.Persist(probe); err != nil {
		return Probe{}, err
	}
	return probe, nil
}

func (m *Manager) Persist(probe Probe) error {
	if err := m.st.RecordSeries("do:history:"+probe.TankCode, probe.Current); err != nil {
		return err
	}
	if err := m.st.Put("do:durable:"+probe.BlowerCode, "ok"); err != nil {
		return err
	}
	return m.st.PutJSON("do:probe:"+probe.TankCode, probe)
}

func (m *Manager) StartAeration(tankCode string, reading float64, fans *blower.Blower) (Probe, error) {
	probe, err := m.Probe(tankCode)
	if err != nil {
		return Probe{}, err
	}
	probe.Current = reading
	// 读数必须先落盘，鼓风机才允许提频；这样重启后也只按最新落盘的读数继续运行。
	if err := m.Persist(probe); err != nil {
		return Probe{}, err
	}
	freq, err := fans.FrequencyForDO(probe.BlowerCode, probe.Target)
	if err != nil {
		return Probe{}, err
	}
	if err := fans.Ramp(probe.BlowerCode, freq); err != nil {
		return Probe{}, err
	}
	return probe, nil
}
