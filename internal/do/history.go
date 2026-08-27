package do

func (m *Manager) History(tankCode string) ([]float64, error) {
	return m.st.ReadSeries("do:history:" + tankCode)
}

func (m *Manager) Latest(tankCode string) (float64, bool) {
	return m.st.SeriesLatest("do:history:" + tankCode)
}
