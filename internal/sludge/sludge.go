package sludge

import (
	"errors"

	"github.com/google/uuid"

	"wwaeration/internal/returnpump"
	"wwaeration/internal/store"
)

type DischargeUnit struct {
	ID            string  `json:"id"`
	Code          string  `json:"code"`
	BasinCode     string  `json:"basinCode"`
	PumpCode      string  `json:"pumpCode"`
	ValveOpen     bool    `json:"valveOpen"`
	Cycle         int     `json:"cycle"`
	Concentration float64 `json:"concentration"`
}

type Manager struct {
	st    *store.Store
	pumps *returnpump.Manager
}

func NewManager(st *store.Store, pumps *returnpump.Manager) *Manager {
	return &Manager{st: st, pumps: pumps}
}

func (m *Manager) Register(code, basinCode, pumpCode string) (DischargeUnit, error) {
	if code == "" || basinCode == "" || pumpCode == "" {
		return DischargeUnit{}, errors.New("unit, basin and pump codes are required")
	}
	unit := DischargeUnit{ID: uuid.NewString(), Code: code, BasinCode: basinCode, PumpCode: pumpCode, Concentration: 8}
	if err := m.st.PutJSON("sludge:unit:"+code, unit); err != nil {
		return DischargeUnit{}, err
	}
	return unit, nil
}

func (m *Manager) Unit(code string) (DischargeUnit, error) {
	var unit DischargeUnit
	found, err := m.st.GetJSON("sludge:unit:"+code, &unit)
	if err != nil {
		return DischargeUnit{}, err
	}
	if !found {
		return DischargeUnit{}, errors.New("sludge unit not found: " + code)
	}
	return unit, nil
}

func (m *Manager) Units() []DischargeUnit {
	units := []DischargeUnit{}
	for _, key := range m.st.Keys() {
		if len(key) <= len("sludge:unit:") || key[:len("sludge:unit:")] != "sludge:unit:" {
			continue
		}
		var unit DischargeUnit
		if _, err := m.st.GetJSON(key, &unit); err == nil {
			units = append(units, unit)
		}
	}
	return units
}
