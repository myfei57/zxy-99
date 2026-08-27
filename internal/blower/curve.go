package blower

import (
	"errors"
	"sort"
)

type Point struct {
	DO   float64 `json:"do"`
	Freq float64 `json:"freq"`
}

func (b *Blower) SetCurve(code string, points []Point) error {
	if len(points) < 2 {
		return errors.New("curve needs at least two points")
	}
	normalized := make([]Point, len(points))
	copy(normalized, points)
	sort.Slice(normalized, func(i, j int) bool { return normalized[i].DO < normalized[j].DO })
	if err := b.st.PutJSON("blower:curve:"+code, normalized); err != nil {
		return err
	}
	b.curveCache[code] = normalized
	return nil
}

func (b *Blower) Recalibrate(code string, points []Point) error {
	if len(points) < 2 {
		return errors.New("curve needs at least two points")
	}
	normalized := make([]Point, len(points))
	copy(normalized, points)
	sort.Slice(normalized, func(i, j int) bool { return normalized[i].DO < normalized[j].DO })
	return b.st.PutJSON("blower:curve:"+code, normalized)
}

func (b *Blower) Curve(code string) ([]Point, error) {
	if cached, ok := b.curveCache[code]; ok {
		return cached, nil
	}
	var points []Point
	found, err := b.st.GetJSON("blower:curve:"+code, &points)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errors.New("curve not found: " + code)
	}
	b.curveCache[code] = points
	return points, nil
}

func (b *Blower) FrequencyForDO(code string, doValue float64) (float64, error) {
	fan, err := b.Fan(code)
	if err != nil {
		return 0, err
	}
	points, err := b.Curve(code)
	if err != nil {
		return fan.MinFreq, nil
	}
	if doValue <= points[0].DO {
		return points[0].Freq, nil
	}
	last := points[len(points)-1]
	if doValue >= last.DO {
		return last.Freq, nil
	}
	for index := 1; index < len(points); index++ {
		if doValue <= points[index].DO {
			low := points[index-1]
			high := points[index]
			ratio := (doValue - low.DO) / (high.DO - low.DO)
			return low.Freq + ratio*(high.Freq-low.Freq), nil
		}
	}
	return last.Freq, nil
}

func (b *Blower) Airflow(code string, freq float64) (float64, error) {
	fan, err := b.Fan(code)
	if err != nil {
		return 0, err
	}
	return freq * fan.AirPerHz, nil
}
