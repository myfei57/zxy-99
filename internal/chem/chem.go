package chem

import (
	"errors"

	"github.com/google/uuid"

	"wwaeration/internal/basin"
	"wwaeration/internal/store"
)

type Doser struct {
	ID          string  `json:"id"`
	Code        string  `json:"code"`
	BasinCode   string  `json:"basinCode"`
	Kind        string  `json:"kind"`
	FeedRate    float64 `json:"feedRate"`
	PumpRunning bool    `json:"pumpRunning"`
	Dose        float64 `json:"dose"`
}

type Manager struct {
	st     *store.Store
	basins *basin.Manager
}

func NewManager(st *store.Store, basins *basin.Manager) *Manager {
	return &Manager{st: st, basins: basins}
}

func (m *Manager) Register(code, basinCode, kind string) (Doser, error) {
	if code == "" || basinCode == "" || kind == "" {
		return Doser{}, errors.New("doser, basin and kind are required")
	}
	doser := Doser{ID: uuid.NewString(), Code: code, BasinCode: basinCode, Kind: kind, FeedRate: 2.5}
	if err := m.st.PutJSON("chem:doser:"+code, doser); err != nil {
		return Doser{}, err
	}
	return doser, nil
}

func (m *Manager) Doser(code string) (Doser, error) {
	var doser Doser
	found, err := m.st.GetJSON("chem:doser:"+code, &doser)
	if err != nil {
		return Doser{}, err
	}
	if !found {
		return Doser{}, errors.New("doser not found: " + code)
	}
	return doser, nil
}

func (m *Manager) Dosers() []Doser {
	dosers := []Doser{}
	for _, key := range m.st.Keys() {
		if len(key) <= len("chem:doser:") || key[:len("chem:doser:")] != "chem:doser:" {
			continue
		}
		var doser Doser
		if _, err := m.st.GetJSON(key, &doser); err == nil {
			dosers = append(dosers, doser)
		}
	}
	return dosers
}
