package console

import (
	"encoding/json"
	"net/http"
)

func (s *Server) sludgeRegister(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code      string `json:"code"`
		BasinCode string `json:"basinCode"`
		PumpCode  string `json:"pumpCode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	unit, err := s.sludge.Register(payload.Code, payload.BasinCode, payload.PumpCode)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "unit": unit})
}

func (s *Server) sludgeDischarge(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.sludge.Discharge(payload.Code); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) sludgeValve(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string `json:"code"`
		Open bool   `json:"open"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if payload.Open {
		if err := s.sludge.ValveOpen(payload.Code); err != nil {
			writeErr(w, err)
			return
		}
	} else {
		if err := s.sludge.ValveClose(payload.Code); err != nil {
			writeErr(w, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) sludgeCycle(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.sludge.CycleStart(payload.Code); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) sludgeSchedule(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string `json:"code"`
		Hour int    `json:"hour"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.sludge.SetSchedule(payload.Code, payload.Hour); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) sludgeStatus(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	status, err := s.sludge.Status(code)
	if err != nil {
		writeErr(w, err)
		return
	}
	valve, _ := s.sludge.ValveState(code)
	cycle, _ := s.sludge.CycleCount(code)
	writeJSON(w, http.StatusOK, map[string]any{"status": status, "valve": valve, "cycle": cycle})
}

func (s *Server) sludgeList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"units": s.sludge.Units()})
}
