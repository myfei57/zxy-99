package do

import (
	"errors"

	"github.com/google/uuid"

	"wwaeration/internal/store"
)

type Probe struct {
	ID            string  `json:"id"`
	TankCode      string  `json:"tankCode"`
	BlowerCode    string  `json:"blowerCode"`
	Current       float64 `json:"current"`
	Setpoint      float64 `json:"setpoint"`
	Target        float64 `json:"target"`
	Protect       float64 `json:"protect"`
	ProtectActive bool    `json:"protectActive"`
	Latched       bool    `json:"latched"`
}

type Manager struct {
	st *store.Store
}

func NewManager(st *store.Store) *Manager {
	return &Manager{st: st}
}

func (m *Manager) RegisterProbe(tankCode, blowerCode string) (Probe, error) {
	if tankCode == "" || blowerCode == "" {
		return Probe{}, errors.New("tank and blower codes are required")
	}
	probe := Probe{ID: uuid.NewString(), TankCode: tankCode, BlowerCode: blowerCode, Setpoint: 2.0, Target: 2.0, Protect: 1.2}
	if err := m.st.PutJSON("do:probe:"+tankCode, probe); err != nil {
		return Probe{}, err
	}
	return probe, nil
}

func (m *Manager) Probe(tankCode string) (Probe, error) {
	var probe Probe
	found, err := m.st.GetJSON("do:probe:"+tankCode, &probe)
	if err != nil {
		return Probe{}, err
	}
	if !found {
		return Probe{}, errors.New("probe not found: " + tankCode)
	}
	return probe, nil
}

func (m *Manager) Probes() []Probe {
	probes := []Probe{}
	for _, key := range m.st.Keys() {
		if len(key) <= len("do:probe:") || key[:len("do:probe:")] != "do:probe:" {
			continue
		}
		var probe Probe
		if _, err := m.st.GetJSON(key, &probe); err == nil {
			probes = append(probes, probe)
		}
	}
	return probes
}
