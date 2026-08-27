package ns

import (
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID    string `json:"id"`
	Level string `json:"level"`
	Code  string `json:"code"`
	Text  string `json:"text"`
	At    string `json:"at"`
}

func (r *Registry) RecordEvent(level, code, text string) error {
	event := Event{ID: uuid.NewString(), Level: level, Code: code, Text: text, At: time.Now().UTC().Format(time.RFC3339)}
	return r.st.PutJSON("ns:event:"+event.ID, event)
}

func (r *Registry) Events() []Event {
	events := []Event{}
	for _, key := range r.st.Keys() {
		if len(key) <= len("ns:event:") || key[:len("ns:event:")] != "ns:event:" {
			continue
		}
		var event Event
		if _, err := r.st.GetJSON(key, &event); err == nil {
			events = append(events, event)
		}
	}
	return events
}
