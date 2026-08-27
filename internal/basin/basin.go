package basin

import (
	"errors"

	"github.com/google/uuid"

	"wwaeration/internal/store"
)

type Basin struct {
	ID           string  `json:"id"`
	Code         string  `json:"code"`
	TrainCode    string  `json:"trainCode"`
	State        string  `json:"state"`
	Level        float64 `json:"level"`
	Volume       float64 `json:"volume"`
	Temperature  float64 `json:"temperature"`
	InfluentOK   bool    `json:"influentOk"`
	MixerRunning bool    `json:"mixerRunning"`
}

type Manager struct {
	st *store.Store
}

func NewManager(st *store.Store) *Manager {
	return &Manager{st: st}
}

func (m *Manager) Register(code, trainCode string) (Basin, error) {
	if code == "" || trainCode == "" {
		return Basin{}, errors.New("basin and train codes are required")
	}
	basin := Basin{ID: uuid.NewString(), Code: code, TrainCode: trainCode, State: "standby", Volume: 5000, Temperature: 24}
	if err := m.st.PutJSON("basin:basin:"+code, basin); err != nil {
		return Basin{}, err
	}
	return basin, nil
}

func (m *Manager) Basin(code string) (Basin, error) {
	var basin Basin
	found, err := m.st.GetJSON("basin:basin:"+code, &basin)
	if err != nil {
		return Basin{}, err
	}
	if !found {
		return Basin{}, errors.New("basin not found: " + code)
	}
	return basin, nil
}

func (m *Manager) Basins() []Basin {
	basins := []Basin{}
	for _, key := range m.st.Keys() {
		if len(key) <= len("basin:basin:") || key[:len("basin:basin:")] != "basin:basin:" {
			continue
		}
		var basin Basin
		if _, err := m.st.GetJSON(key, &basin); err == nil {
			basins = append(basins, basin)
		}
	}
	return basins
}
