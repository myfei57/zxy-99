package blower

import "errors"

func (b *Blower) Ramp(code string, target float64) error {
	fan, err := b.Fan(code)
	if err != nil {
		return err
	}
	// 溶解氧读数落盘完成之前不允许风机提频；重启后也必须等最新读数落盘才能动作，
	// 否则会按重启前的旧读数继续加风，导致池面翻花、出水溶解氧冲高。
	if !b.durableReading(code) {
		return errors.New("dissolved oxygen reading not persisted; cannot ramp blower " + code)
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
