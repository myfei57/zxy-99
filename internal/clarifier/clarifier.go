package clarifier

import (
	"errors"

	"github.com/google/uuid"

	"wwaeration/internal/store"
)

type Clarifier struct {
	ID            string  `json:"id"`
	Code          string  `json:"code"`
	TrainCode     string  `json:"trainCode"`
	Level         float64 `json:"level"`
	InfluentRate  float64 `json:"influentRate"`
	SludgeBlanket float64 `json:"sludgeBlanket"`
	Weir          float64 `json:"weir"`
}

type Manager struct {
	st *store.Store
}

func NewManager(st *store.Store) *Manager {
	return &Manager{st: st}
}

func (m *Manager) Register(code, trainCode string) (Clarifier, error) {
	if code == "" || trainCode == "" {
		return Clarifier{}, errors.New("clarifier and train codes are required")
	}
	clarifier := Clarifier{ID: uuid.NewString(), Code: code, TrainCode: trainCode, Weir: 2.5}
	if err := m.st.PutJSON("clarifier:clarifier:"+code, clarifier); err != nil {
		return Clarifier{}, err
	}
	return clarifier, nil
}

func (m *Manager) Clarifier(code string) (Clarifier, error) {
	var clarifier Clarifier
	found, err := m.st.GetJSON("clarifier:clarifier:"+code, &clarifier)
	if err != nil {
		return Clarifier{}, err
	}
	if !found {
		return Clarifier{}, errors.New("clarifier not found: " + code)
	}
	return clarifier, nil
}

func (m *Manager) Clarifiers() []Clarifier {
	clarifiers := []Clarifier{}
	for _, key := range m.st.Keys() {
		if len(key) <= len("clarifier:clarifier:") || key[:len("clarifier:clarifier:")] != "clarifier:clarifier:" {
			continue
		}
		var clarifier Clarifier
		if _, err := m.st.GetJSON(key, &clarifier); err == nil {
			clarifiers = append(clarifiers, clarifier)
		}
	}
	return clarifiers
}
