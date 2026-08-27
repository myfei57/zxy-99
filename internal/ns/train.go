package ns

import (
	"errors"

	"github.com/google/uuid"
)

type Train struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	PlantCode string `json:"plantCode"`
	Name      string `json:"name"`
	Mode      string `json:"mode"`
	BasinCode string `json:"basinCode"`
}

func (r *Registry) RegisterTrain(plantCode, code, name string) (Train, error) {
	if code == "" || name == "" {
		return Train{}, errors.New("train code and name are required")
	}
	train := Train{ID: uuid.NewString(), Code: code, PlantCode: plantCode, Name: name, Mode: "idle"}
	if err := r.st.PutJSON("ns:train:"+code, train); err != nil {
		return Train{}, err
	}
	plant, err := r.Plant(plantCode)
	if err != nil {
		return Train{}, err
	}
	for _, existing := range plant.Trains {
		if existing == code {
			return train, nil
		}
	}
	plant.Trains = append(plant.Trains, code)
	if err := r.st.PutJSON("ns:plant:"+plantCode, plant); err != nil {
		return Train{}, err
	}
	return train, nil
}

func (r *Registry) Train(code string) (Train, error) {
	var train Train
	found, err := r.st.GetJSON("ns:train:"+code, &train)
	if err != nil {
		return Train{}, err
	}
	if !found {
		return Train{}, errors.New("train not found: " + code)
	}
	return train, nil
}

func (r *Registry) Trains() []Train {
	trains := []Train{}
	for _, key := range r.st.Keys() {
		if len(key) <= len("ns:train:") || key[:len("ns:train:")] != "ns:train:" {
			continue
		}
		var train Train
		if _, err := r.st.GetJSON(key, &train); err == nil {
			trains = append(trains, train)
		}
	}
	return trains
}

func (r *Registry) SetTrainMode(code, mode string) error {
	train, err := r.Train(code)
	if err != nil {
		return err
	}
	train.Mode = mode
	return r.st.PutJSON("ns:train:"+code, train)
}

func (r *Registry) TrainMode(code string) (string, error) {
	train, err := r.Train(code)
	if err != nil {
		return "", err
	}
	return train.Mode, nil
}
