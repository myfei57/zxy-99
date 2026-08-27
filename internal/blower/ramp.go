package blower

import "errors"

func (b *Blower) Ramp(code string, target float64) error {
	if !b.durableReading(code) {
		return errors.New("ramp refused: no durable DO reading")
	}
	fan, err := b.Fan(code)
	if err != nil {
		return err
	}
	freq := target
	if freq < fan.MinFreq {
		freq = fan.MinFreq
	}
	if freq > fan.MaxFreq {
		freq = fan.MaxFreq
	}
	fan.Frequency = freq
	air, err := b.Airflow(code, freq)
	if err != nil {
		return err
	}
	fan.Airflow = air
	return b.st.PutJSON("blower:fan:"+code, fan)
}

func (b *Blower) CapMinimum(code string) error {
	fan, err := b.Fan(code)
	if err != nil {
		return err
	}
	fan.Latched = true
	fan.Frequency = fan.MinFreq
	air, err := b.Airflow(code, fan.MinFreq)
	if err != nil {
		return err
	}
	fan.Airflow = air
	return b.st.PutJSON("blower:fan:"+code, fan)
}

func (b *Blower) durableReading(code string) bool {
	value, ok := b.st.Get("do:durable:" + code)
	return ok && value == "ok"
}
