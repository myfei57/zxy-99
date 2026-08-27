package ns

import (
	"time"

	"github.com/google/uuid"
)

func (r *Registry) RecordOp(operator, action, target string) error {
	return r.st.AppendAudit(map[string]string{
		"id":       uuid.NewString(),
		"kind":     "op",
		"operator": operator,
		"action":   action,
		"target":   target,
		"at":       time.Now().UTC().Format(time.RFC3339),
	})
}

func (r *Registry) Ops() ([]map[string]string, error) {
	records, err := r.st.ReadAudit()
	if err != nil {
		return nil, err
	}
	ops := []map[string]string{}
	for _, record := range records {
		if record["kind"] == "op" {
			ops = append(ops, record)
		}
	}
	return ops, nil
}
