package chem

func CalcDose(volume, currentCOD, targetCOD float64) float64 {
	if volume <= 0 || targetCOD <= currentCOD {
		return 0
	}
	return (targetCOD - currentCOD) * volume * 0.001
}
