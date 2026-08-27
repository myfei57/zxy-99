package ns

import (
	"errors"

	"github.com/google/uuid"

	"wwaeration/internal/store"
)

type Plant struct {
	ID     string   `json:"id"`
	Code   string   `json:"code"`
	Name   string   `json:"name"`
	Area   string   `json:"area"`
	Region string   `json:"region"`
	Trains []string `json:"trains"`
}

type Registry struct {
	st *store.Store
}

func NewRegistry(st *store.Store) *Registry {
	return &Registry{st: st}
}

func (r *Registry) RegisterPlant(code, name, area, region string) (Plant, error) {
	if code == "" || name == "" {
		return Plant{}, errors.New("plant code and name are required")
	}
	plant := Plant{ID: uuid.NewString(), Code: code, Name: name, Area: area, Region: region, Trains: []string{}}
	if err := r.st.PutJSON("ns:plant:"+code, plant); err != nil {
		return Plant{}, err
	}
	return plant, nil
}

func (r *Registry) Plant(code string) (Plant, error) {
	var plant Plant
	found, err := r.st.GetJSON("ns:plant:"+code, &plant)
	if err != nil {
		return Plant{}, err
	}
	if !found {
		return Plant{}, errors.New("plant not found: " + code)
	}
	return plant, nil
}

func (r *Registry) Plants() []Plant {
	plants := []Plant{}
	for _, key := range r.st.Keys() {
		if len(key) <= len("ns:plant:") || key[:len("ns:plant:")] != "ns:plant:" {
			continue
		}
		var plant Plant
		if _, err := r.st.GetJSON(key, &plant); err == nil {
			plants = append(plants, plant)
		}
	}
	return plants
}
