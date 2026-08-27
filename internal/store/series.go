package store

import "encoding/json"

func (s *Store) RecordSeries(key string, value float64) error {
	values, err := s.ReadSeries(key)
	if err != nil {
		return err
	}
	values = append(values, value)
	raw, err := json.Marshal(values)
	if err != nil {
		return err
	}
	return s.Put(key, string(raw))
}

func (s *Store) ReadSeries(key string) ([]float64, error) {
	raw, ok := s.Get(key)
	if !ok {
		return []float64{}, nil
	}
	var values []float64
	if err := json.Unmarshal([]byte(raw), &values); err != nil {
		return nil, err
	}
	return values, nil
}

func (s *Store) SeriesLatest(key string) (float64, bool) {
	values, err := s.ReadSeries(key)
	if err != nil || len(values) == 0 {
		return 0, false
	}
	return values[len(values)-1], true
}
