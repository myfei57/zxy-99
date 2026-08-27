package aero

import (
	"errors"

	"github.com/google/uuid"

	"wwaeration/internal/store"
	"wwaeration/internal/valve"
)

type Tank struct {
	ID         string `json:"id"`
	Code       string `json:"code"`
	TrainCode  string `json:"trainCode"`
	State      string `json:"state"`
	ValveCode  string `json:"valveCode"`
	BlowerCode string `json:"blowerCode"`
}

type Manager struct {
	st     *store.Store
	valves *valve.Manager
}

func NewManager(st *store.Store, valves *valve.Manager) *Manager {
	return &Manager{st: st, valves: valves}
}

func (m *Manager) Register(code, trainCode, valveCode, blowerCode string) (Tank, error) {
	if code == "" || trainCode == "" {
		return Tank{}, errors.New("tank and train codes are required")
	}
	tank := Tank{ID: uuid.NewString(), Code: code, TrainCode: trainCode, State: "idle", ValveCode: valveCode, BlowerCode: blowerCode}
	if err := m.st.PutJSON("aero:tank:"+code, tank); err != nil {
		return Tank{}, err
	}
	return tank, nil
}

func (m *Manager) Tank(code string) (Tank, error) {
	var tank Tank
	found, err := m.st.GetJSON("aero:tank:"+code, &tank)
	if err != nil {
		return Tank{}, err
	}
	if !found {
		return Tank{}, errors.New("aeration tank not found: " + code)
	}
	return tank, nil
}

func (m *Manager) Tanks() []Tank {
	tanks := []Tank{}
	for _, key := range m.st.Keys() {
		if len(key) <= len("aero:tank:") || key[:len("aero:tank:")] != "aero:tank:" {
			continue
		}
		var tank Tank
		if _, err := m.st.GetJSON(key, &tank); err == nil {
			tanks = append(tanks, tank)
		}
	}
	return tanks
}
