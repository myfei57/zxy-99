package blower

func (b *Blower) Release(code string) error {
	fan, err := b.Fan(code)
	if err != nil {
		return err
	}
	if !fan.Latched {
		return nil
	}
	return b.st.PutJSON("blower:fan:"+code, fan)
}
