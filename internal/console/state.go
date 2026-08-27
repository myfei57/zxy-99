package console

import (
	"encoding/json"
	"net/http"
)

func (s *Server) state(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"revision": s.st.Revision(),
		"keys":     s.st.Keys(),
		"snapshot": s.st.Snapshot(),
	})
}

func (s *Server) storeRestore(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Pairs map[string]string `json:"pairs"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.st.PutMany(payload.Pairs); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) storeDelete(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Key string `json:"key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.st.Delete(payload.Key); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
