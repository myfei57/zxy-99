package console

import (
	"encoding/json"
	"net/http"
)

func (s *Server) pumpRegister(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code      string `json:"code"`
		BasinCode string `json:"basinCode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	pump, err := s.pumps.Register(payload.Code, payload.BasinCode)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "pump": pump})
}

func (s *Server) pumpStart(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.pumps.Start(payload.Code); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) pumpStop(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.pumps.Stop(payload.Code); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) pumpRate(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string  `json:"code"`
		Rate float64 `json:"rate"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.pumps.SetRate(payload.Code, payload.Rate); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) pumpStatus(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	status, err := s.pumps.Status(code)
	if err != nil {
		writeErr(w, err)
		return
	}
	running, _ := s.pumps.IsRunning(code)
	writeJSON(w, http.StatusOK, map[string]any{"status": status, "running": running})
}

func (s *Server) pumpList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"pumps": s.pumps.Pumps()})
}
