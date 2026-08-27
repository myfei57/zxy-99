package ns

import (
	"errors"
	"strings"
)

type Resolved struct {
	Kind  string `json:"kind"`
	Code  string `json:"code"`
	Label string `json:"label"`
}

func (r *Registry) Resolve(code string) (Resolved, error) {
	if strings.HasPrefix(code, "train:") {
		train, err := r.Train(strings.TrimPrefix(code, "train:"))
		if err != nil {
			return Resolved{}, err
		}
		return Resolved{Kind: "train", Code: train.Code, Label: train.Name}, nil
	}
	if strings.HasPrefix(code, "plant:") {
		plant, err := r.Plant(strings.TrimPrefix(code, "plant:"))
		if err != nil {
			return Resolved{}, err
		}
		return Resolved{Kind: "plant", Code: plant.Code, Label: plant.Name}, nil
	}
	return Resolved{}, errors.New("unresolved code: " + code)
}
