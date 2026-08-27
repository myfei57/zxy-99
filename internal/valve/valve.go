package valve

import (
	"errors"

	"github.com/google/uuid"

	"wwaeration/internal/store"
)

type Valve struct {
	ID       string  `json:"id"`
	Code     string  `json:"code"`
	TankCode string  `json:"tankCode"`
	Opening  float64 `json:"opening"`
	Target   float64 `json:"target"`
	Open     bool    `json:"open"`
	Latched  bool    `json:"latched"`
}

type Manager struct {
	st *store.Store
}

func NewManager(st *store.Store) *Manager {
	return &Manager{st: st}
}

func (m *Manager) Register(code, tankCode string) (Valve, error) {
	if code == "" || tankCode == "" {
		return Valve{}, errors.New("valve and tank codes are required")
	}
	valve := Valve{ID: uuid.NewString(), Code: code, TankCode: tankCode}
	if err := m.st.PutJSON("valve:valve:"+code, valve); err != nil {
		return Valve{}, err
	}
	return valve, nil
}

func (m *Manager) Valve(code string) (Valve, error) {
	var valve Valve
	found, err := m.st.GetJSON("valve:valve:"+code, &valve)
	if err != nil {
		return Valve{}, err
	}
	if !found {
		return Valve{}, errors.New("valve not found: " + code)
	}
	return valve, nil
}

func (m *Manager) Valves() []Valve {
	valves := []Valve{}
	for _, key := range m.st.Keys() {
		if len(key) <= len("valve:valve:") || key[:len("valve:valve:")] != "valve:valve:" {
			continue
		}
		var valve Valve
		if _, err := m.st.GetJSON(key, &valve); err == nil {
			valves = append(valves, valve)
		}
	}
	return valves
}
