package console

import (
	"encoding/json"
	"net/http"
)

func (s *Server) aeroRegister(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code       string `json:"code"`
		TrainCode  string `json:"trainCode"`
		ValveCode  string `json:"valveCode"`
		BlowerCode string `json:"blowerCode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	tank, err := s.tanks.Register(payload.Code, payload.TrainCode, payload.ValveCode, payload.BlowerCode)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "tank": tank})
}

func (s *Server) aeroStart(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.tanks.StartAeration(payload.Code); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) aeroStop(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.tanks.StopAeration(payload.Code); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) aeroSwitch(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		FromTank string `json:"fromTank"`
		ToTank   string `json:"toTank"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.tanks.Switch(payload.FromTank, payload.ToTank); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) aeroRamp(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Code string  `json:"code"`
		Freq float64 `json:"freq"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.tanks.Ramp(payload.Code, payload.Freq); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) aeroStatus(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	status, err := s.tanks.Status(code)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": status})
}

func (s *Server) aeroList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"tanks": s.tanks.Tanks(), "aerating": s.tanks.Aerating()})
}
