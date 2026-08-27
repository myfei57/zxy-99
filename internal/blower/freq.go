package blower

import (
	"errors"
	"strconv"
)

func (b *Blower) SetFrequency(code string, freq float64) error {
	fan, err := b.Fan(code)
	if err != nil {
		return err
	}
	fan.Frequency = freq
	air, err := b.Airflow(code, freq)
	if err != nil {
		return err
	}
	fan.Airflow = air
	if err := b.st.PutJSON("blower:fan:"+code, fan); err != nil {
		return err
	}
	if freq < fan.MinFreq || freq > fan.MaxFreq {
		return errors.New("frequency out of range: " + strconv.FormatFloat(freq, 'f', 1, 64))
	}
	return nil
}

func (b *Blower) ValidateFrequency(code string, freq float64) error {
	fan, err := b.Fan(code)
	if err != nil {
		return err
	}
	if freq < fan.MinFreq || freq > fan.MaxFreq {
		return errors.New("frequency out of range: " + strconv.FormatFloat(freq, 'f', 1, 64))
	}
	return nil
}
