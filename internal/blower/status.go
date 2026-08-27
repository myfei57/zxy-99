package blower

type Status struct {
	Code      string  `json:"code"`
	Frequency float64 `json:"frequency"`
	MinFreq   float64 `json:"minFreq"`
	MaxFreq   float64 `json:"maxFreq"`
	Airflow   float64 `json:"airflow"`
	Latched   bool    `json:"latched"`
	Protected bool    `json:"protected"`
	ProtectDO float64 `json:"protectDo"`
}

func (b *Blower) Status(code string) (Status, error) {
	fan, err := b.Fan(code)
	if err != nil {
		return Status{}, err
	}
	return Status{
		Code:      fan.Code,
		Frequency: fan.Frequency,
		MinFreq:   fan.MinFreq,
		MaxFreq:   fan.MaxFreq,
		Airflow:   fan.Airflow,
		Latched:   fan.Latched,
		Protected: fan.Protected,
		ProtectDO: fan.ProtectDO,
	}, nil
}
