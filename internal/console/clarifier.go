package console

import (
	"encoding/json"
	"net/http"
)

func (s *Server) clarifierRegister(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code      string `json:"code"`
		TrainCode string `json:"trainCode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	clarifier, err := s.clarifiers.Register(payload.Code, payload.TrainCode)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "clarifier": clarifier})
}

func (s *Server) clarifierLevel(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code  string  `json:"code"`
		Level float64 `json:"level"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.clarifiers.SetLevel(payload.Code, payload.Level); err != nil {
		writeErr(w, err)
		return
	}
	risk, _ := s.clarifiers.OverflowRisk(payload.Code)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "overflowRisk": risk})
}

func (s *Server) clarifierInfluent(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string  `json:"code"`
		Rate float64 `json:"rate"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.clarifiers.ReportInfluent(payload.Code, payload.Rate); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) clarifierBlanket(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code    string  `json:"code"`
		Blanket float64 `json:"blanket"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.clarifiers.SetBlanket(payload.Code, payload.Blanket); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) clarifierWeir(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string  `json:"code"`
		Weir float64 `json:"weir"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.clarifiers.SetWeir(payload.Code, payload.Weir); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) clarifierStatus(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	status, err := s.clarifiers.Status(code)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": status})
}

func (s *Server) clarifierList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"clarifiers": s.clarifiers.Clarifiers()})
}
