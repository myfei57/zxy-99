package ns

type Diagnostics struct {
	Plants int `json:"plants"`
	Trains int `json:"trains"`
	Events int `json:"events"`
}

func (r *Registry) Diagnostics() Diagnostics {
	return Diagnostics{Plants: len(r.Plants()), Trains: len(r.Trains()), Events: len(r.Events())}
}
