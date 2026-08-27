package sludge

import "errors"

func (m *Manager) SetSchedule(code string, hour int) error {
	if hour < 0 || hour > 23 {
		return errors.New("schedule hour must be between 0 and 23")
	}
	return m.st.Put("sludge:schedule:"+code, intString(hour))
}

func (m *Manager) NextRun(code string) (int, error) {
	value, ok := m.st.Get("sludge:schedule:" + code)
	if !ok {
		return 0, errors.New("schedule not set: " + code)
	}
	return parseInt(value)
}

func intString(value int) string {
	if value == 0 {
		return "0"
	}
	digits := []byte{}
	remaining := value
	for remaining > 0 {
		digits = append([]byte{byte('0' + remaining%10)}, digits...)
		remaining /= 10
	}
	return string(digits)
}

func parseInt(value string) (int, error) {
	if value == "" {
		return 0, errors.New("empty integer")
	}
	result := 0
	for _, char := range value {
		if char < '0' || char > '9' {
			return 0, errors.New("invalid integer")
		}
		result = result*10 + int(char-'0')
	}
	return result, nil
}
