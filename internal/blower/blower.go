package blower

import (
	"errors"

	"github.com/google/uuid"

	"wwaeration/internal/store"
)

type Fan struct {
	ID        string  `json:"id"`
	Code      string  `json:"code"`
	Frequency float64 `json:"frequency"`
	MinFreq   float64 `json:"minFreq"`
	MaxFreq   float64 `json:"maxFreq"`
	AirPerHz  float64 `json:"airPerHz"`
	Airflow   float64 `json:"airflow"`
	Latched   bool    `json:"latched"`
	Protected bool    `json:"protected"`
	ProtectDO float64 `json:"protectDo"`
}

type Blower struct {
	st         *store.Store
	curveCache map[string][]Point
}

func NewBlower(st *store.Store) *Blower {
	return &Blower{st: st, curveCache: map[string][]Point{}}
}

func (b *Blower) Register(code string, minFreq, maxFreq, airPerHz float64) (Fan, error) {
	if code == "" || minFreq >= maxFreq || minFreq <= 0 || airPerHz <= 0 {
		return Fan{}, errors.New("invalid blower registration")
	}
	fan := Fan{ID: uuid.NewString(), Code: code, MinFreq: minFreq, MaxFreq: maxFreq, AirPerHz: airPerHz, ProtectDO: 1.2}
	if err := b.st.PutJSON("blower:fan:"+code, fan); err != nil {
		return Fan{}, err
	}
	return fan, nil
}

func (b *Blower) Fan(code string) (Fan, error) {
	var fan Fan
	found, err := b.st.GetJSON("blower:fan:"+code, &fan)
	if err != nil {
		return Fan{}, err
	}
	if !found {
		return Fan{}, errors.New("blower not found: " + code)
	}
	return fan, nil
}

func (b *Blower) Fans() []Fan {
	fans := []Fan{}
	for _, key := range b.st.Keys() {
		if len(key) <= len("blower:fan:") || key[:len("blower:fan:")] != "blower:fan:" {
			continue
		}
		var fan Fan
		if _, err := b.st.GetJSON(key, &fan); err == nil {
			fans = append(fans, fan)
		}
	}
	return fans
}
