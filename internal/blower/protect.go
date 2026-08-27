package blower

func (b *Blower) Protect(code string, doValue float64) error {
	fan, err := b.Fan(code)
	if err != nil {
		return err
	}
	fan.ProtectDO = doValue
	fan.Protected = true
	return b.st.PutJSON("blower:fan:"+code, fan)
}

func (b *Blower) ReleaseProtect(code string) error {
	fan, err := b.Fan(code)
	if err != nil {
		return err
	}
	fan.Protected = false
	return b.st.PutJSON("blower:fan:"+code, fan)
}

func (b *Blower) Protected(code string) (bool, error) {
	fan, err := b.Fan(code)
	if err != nil {
		return false, err
	}
	return fan.Protected, nil
}
