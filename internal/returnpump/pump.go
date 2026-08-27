package returnpump

import (
	"errors"

	"github.com/google/uuid"

	"wwaeration/internal/basin"
	"wwaeration/internal/store"
)

type Pump struct {
	ID        string  `json:"id"`
	Code      string  `json:"code"`
	BasinCode string  `json:"basinCode"`
	Running   bool    `json:"running"`
	Rate      float64 `json:"rate"`
}

type Manager struct {
	st     *store.Store
	basins *basin.Manager
}

func NewManager(st *store.Store, basins *basin.Manager) *Manager {
	return &Manager{st: st, basins: basins}
}

func (m *Manager) Register(code, basinCode string) (Pump, error) {
	if code == "" || basinCode == "" {
		return Pump{}, errors.New("pump and basin codes are required")
	}
	pump := Pump{ID: uuid.NewString(), Code: code, BasinCode: basinCode, Rate: 20}
	if err := m.st.PutJSON("returnpump:pump:"+code, pump); err != nil {
		return Pump{}, err
	}
	return pump, nil
}

func (m *Manager) Pump(code string) (Pump, error) {
	var pump Pump
	found, err := m.st.GetJSON("returnpump:pump:"+code, &pump)
	if err != nil {
		return Pump{}, err
	}
	if !found {
		return Pump{}, errors.New("return pump not found: " + code)
	}
	return pump, nil
}

func (m *Manager) Pumps() []Pump {
	pumps := []Pump{}
	for _, key := range m.st.Keys() {
		if len(key) <= len("returnpump:pump:") || key[:len("returnpump:pump:")] != "returnpump:pump:" {
			continue
		}
		var pump Pump
		if _, err := m.st.GetJSON(key, &pump); err == nil {
			pumps = append(pumps, pump)
		}
	}
	return pumps
}
